package geminicreator

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const scriptUIAGemini = `
Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes
Add-Type -AssemblyName System.Windows.Forms
$ErrorActionPreference = 'Stop'
$exe = $env:GC_GEMINI_EXE
$promptFile = $env:GC_PROMPT_FILE
$filesRaw = $env:GC_FILES
$timeoutSec = [int]$env:GC_TIMEOUT_SEC
if (-not (Get-Process -Name Gemini -ErrorAction SilentlyContinue)) {
    Start-Process -FilePath $exe | Out-Null
    Start-Sleep -Seconds 4
}
$root = [System.Windows.Automation.AutomationElement]::RootElement
$cond = New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty, "Gemini")
$win = $root.FindFirst([System.Windows.Automation.TreeScope]::Children, $cond)
if ($null -eq $win) { Write-Output "STATUS:ERRO:janela Gemini nao encontrada"; exit 1 }
$win.SetFocus()
Start-Sleep -Milliseconds 500
$allTxt = ($win.FindAll([System.Windows.Automation.TreeScope]::Descendants, [System.Windows.Automation.Condition]::TrueCondition) | ForEach-Object { $_.Current.Name }) -join " "
if ($allTxt -match "Sign in|Fazer login" -and $allTxt -notmatch "Ask Gemini|Peça ao Gemini|Pergunte ao Gemini") {
    Write-Output "STATUS:BLOQUEADO"; exit 0
}
[System.Windows.Forms.SendKeys]::SendWait("^+o")
Start-Sleep -Seconds 1
$alvoPt = "Tare" + "fas"
$alvoEn = "Tas" + "ks"
$btnExec = $win.FindFirst([System.Windows.Automation.TreeScope]::Descendants, (New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty, $alvoPt)))
if ($null -eq $btnExec) { $btnExec = $win.FindFirst([System.Windows.Automation.TreeScope]::Descendants, (New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty, $alvoEn))) }
if ($null -ne $btnExec) { try { $btnExec.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke(); Start-Sleep -Milliseconds 700 } catch {} }
$arquivos = $filesRaw -split '\|'
foreach ($arq in $arquivos) {
    if ([string]::IsNullOrWhiteSpace($arq)) { continue }
    $col = New-Object System.Collections.Specialized.StringCollection
    [void]$col.Add($arq)
    [System.Windows.Forms.Clipboard]::SetFileDropList($col)
    [System.Windows.Forms.SendKeys]::SendWait("^v")
    Start-Sleep -Milliseconds 900
}
$prompt = Get-Content -Raw -Encoding UTF8 -Path $promptFile
[System.Windows.Forms.Clipboard]::SetText($prompt)
[System.Windows.Forms.SendKeys]::SendWait("^v")
Start-Sleep -Milliseconds 600
[System.Windows.Forms.SendKeys]::SendWait("{ENTER}")
$limite = (Get-Date).AddSeconds($timeoutSec)
while ((Get-Date) -lt $limite) {
    Start-Sleep -Seconds 3
    $txts = ($win.FindAll([System.Windows.Automation.TreeScope]::Descendants, [System.Windows.Automation.Condition]::TrueCondition) | ForEach-Object { $_.Current.Name }) -join [Environment]::NewLine
    if ($txts -notmatch "Stop response|Parar resposta|Generating") {
        Write-Output "STATUS:OK"
        Write-Output ("RESPOSTA:" + $txts)
        exit 0
    }
}
Write-Output "STATUS:TIMEOUT"
`

// DriverGeminiApp opera o aplicativo desktop Gemini.exe via Windows UI Automation.
type DriverGeminiApp struct {
	CaminhoExe  string
	DetectarExe func() (string, error)
	ExecutarPS  func(ctx context.Context, script string, env []string) (string, error)
}

// DetectarGeminiExe localiza Gemini.exe na instalacao padrao do usuario.
func DetectarGeminiExe() (string, error) {
	local := os.Getenv("LOCALAPPDATA")
	if strings.TrimSpace(local) == "" {
		return "", fmt.Errorf("%w: LOCALAPPDATA vazio", ErrEntradaInvalida)
	}
	direto := filepath.Join(local, "Google", "Gemini", "Gemini.exe")
	if info, err := os.Stat(direto); err == nil && !info.IsDir() {
		return direto, nil
	}
	matches, _ := filepath.Glob(filepath.Join(local, "Google", "Gemini", "app-*", "Gemini.exe"))
	if len(matches) > 0 {
		return matches[len(matches)-1], nil
	}
	return "", fmt.Errorf("%w: Gemini.exe nao encontrado em %s", ErrEntradaInvalida, local)
}

// Executar envia os 3 arquivos e o prompt ao Gemini.exe via UIA e grava a resposta.
func (d *DriverGeminiApp) Executar(ctx context.Context, sol Solicitacao) (ResultadoItem, error) {
	inicio := time.Now()
	res := ResultadoItem{
		Slug:     sol.Bastao.Slug,
		Nome:     sol.Bastao.Nome,
		Arquivos: append([]string(nil), sol.Arquivos...),
	}
	exe, err := d.resolverExe()
	if err != nil {
		res.Status, res.Erro, res.DuracaoMs = "erro", err.Error(), time.Since(inicio).Milliseconds()
		return res, err
	}
	saida, err := d.rodarScriptUIA(ctx, exe, sol)
	if err != nil {
		res.Status, res.Erro, res.DuracaoMs = classificarStatusErro(err), err.Error(), time.Since(inicio).Milliseconds()
		return res, err
	}
	saidas, err := salvarRespostaMarkdown(sol.DirSaida, sol.Bastao.Slug, saida)
	if err != nil {
		res.Status, res.Erro, res.DuracaoMs = "erro", err.Error(), time.Since(inicio).Milliseconds()
		return res, err
	}
	res.Status, res.Saidas, res.DuracaoMs = "sucesso", saidas, time.Since(inicio).Milliseconds()
	return res, nil
}

func (d *DriverGeminiApp) resolverExe() (string, error) {
	if strings.TrimSpace(d.CaminhoExe) != "" {
		info, err := os.Stat(d.CaminhoExe)
		if err != nil || info.IsDir() {
			return "", fmt.Errorf("%w: Gemini.exe ausente em %q", ErrEntradaInvalida, d.CaminhoExe)
		}
		return d.CaminhoExe, nil
	}
	if d.DetectarExe != nil {
		return d.DetectarExe()
	}
	return DetectarGeminiExe()
}

func (d *DriverGeminiApp) rodarScriptUIA(ctx context.Context, exe string, sol Solicitacao) (string, error) {
	tmpPrompt, err := os.CreateTemp("", "gc-prompt-*.txt")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.Remove(tmpPrompt.Name()) }()
	if _, err := tmpPrompt.WriteString(sol.Bastao.Prompt); err != nil {
		_ = tmpPrompt.Close()
		return "", err
	}
	_ = tmpPrompt.Close()
	timeoutSec := int(sol.Timeout.Seconds())
	if timeoutSec <= 0 {
		timeoutSec = 900
	}
	env := append(os.Environ(),
		"GC_GEMINI_EXE="+exe,
		"GC_PROMPT_FILE="+tmpPrompt.Name(),
		"GC_FILES="+strings.Join(sol.Arquivos, "|"),
		fmt.Sprintf("GC_TIMEOUT_SEC=%d", timeoutSec),
	)
	runner := d.ExecutarPS
	if runner == nil {
		runner = executarPowerShellPadrao
	}
	out, err := runner(ctx, scriptUIAGemini, env)
	if err != nil {
		return "", fmt.Errorf("gemini-app: %w", err)
	}
	return interpretarSaidaUIA(out)
}

func interpretarSaidaUIA(out string) (string, error) {
	texto := strings.ReplaceAll(out, "\r\n", "\n")
	if strings.Contains(texto, "STATUS:BLOQUEADO") {
		return "", ErrSessaoBloqueada
	}
	if strings.Contains(texto, "STATUS:TIMEOUT") {
		return "", ErrTimeoutGeracao
	}
	if idx := strings.Index(texto, "RESPOSTA:"); idx >= 0 {
		return strings.TrimSpace(texto[idx+len("RESPOSTA:"):]), nil
	}
	if strings.Contains(texto, "STATUS:OK") {
		return strings.TrimSpace(texto), nil
	}
	return "", fmt.Errorf("gemini-app: saida inesperada: %s", strings.TrimSpace(texto))
}

func executarPowerShellPadrao(ctx context.Context, script string, env []string) (string, error) {
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-STA", "-Command", script)
	cmd.Env = env
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		return buf.String(), fmt.Errorf("%w: %s", err, strings.TrimSpace(buf.String()))
	}
	return buf.String(), nil
}
