package vetores

import (
	"errors"
	"math"
	"sort"
)

// KMeansResultado guarda centroides normalizados e metadados de convergencia.
type KMeansResultado struct {
	K          int
	Assignments []int
	Centroids  [][]float64
	Distances  []float64
	Inertia    float64
	Iterations int
}

// KMeans executa agrupamento deterministico estilo k-means++ (sem aleatoriedade).
// Vetores vazios retornam erro explicito.
func KMeans(points [][]float64, k int, maxIter int) (KMeansResultado, error) {
	if len(points) == 0 {
		return KMeansResultado{}, errors.New("vetores: conjunto vazio para clustering")
	}
	dim := len(points[0])
	if dim == 0 {
		return KMeansResultado{}, errors.New("vetores: dimensao zero para clustering")
	}
	for _, p := range points {
		if len(p) != dim {
			return KMeansResultado{}, errors.New("vetores: dimensoes heterogeneas no clustering")
		}
	}
	if k <= 0 {
		k = 1
	}
	if k > len(points) {
		k = len(points)
	}
	if maxIter <= 0 {
		maxIter = 30
	}

	centroids := inicializarCentroidesDeterministico(points, k)
	assignments := make([]int, len(points))
	distances := make([]float64, len(points))
	for i := range assignments {
		assignments[i] = -1
	}

	iters := 0
	for it := 0; it < maxIter; it++ {
		iters = it + 1
		changed := atribuirPontos(points, centroids, assignments, distances)
		recalcularCentroides(points, centroids, assignments)
		if !changed {
			break
		}
	}
	atribuirPontos(points, centroids, assignments, distances)
	var inertia float64
	for _, d := range distances {
		inertia += d * d
	}

	return KMeansResultado{
		K:           k,
		Assignments: assignments,
		Centroids:   centroids,
		Distances:   distances,
		Inertia:     math.Round(inertia*1e6) / 1e6,
		Iterations:  iters,
	}, nil
}

// inicializarCentroidesDeterministico escolhe k centroides iniciais por maxima distancia minima
// (variante deterministica do k-means++, garante reprodutibilidade exata em CI/testes).
func inicializarCentroidesDeterministico(points [][]float64, k int) [][]float64 {
	centroids := make([][]float64, 0, k)
	first := make([]float64, len(points[0]))
	copy(first, points[0])
	centroids = append(centroids, first)

	minDistSq := make([]float64, len(points))
	for i := range points {
		d := distEuclidiana(points[i], first)
		minDistSq[i] = d * d
	}

	for len(centroids) < k {
		bestIdx := 0
		bestDist := -1.0
		for i, dSq := range minDistSq {
			if dSq > bestDist {
				bestDist = dSq
				bestIdx = i
			}
		}
		next := make([]float64, len(points[bestIdx]))
		copy(next, points[bestIdx])
		centroids = append(centroids, next)

		for i := range points {
			d := distEuclidiana(points[i], next)
			if dSq := d * d; dSq < minDistSq[i] {
				minDistSq[i] = dSq
			}
		}
	}
	return centroids
}

func atribuirPontos(points, centroids [][]float64, assignments []int, distances []float64) bool {
	changed := false
	for i, p := range points {
		bestC := 0
		bestD := math.Inf(1)
		for cIdx, c := range centroids {
			d := distEuclidiana(p, c)
			if d < bestD {
				bestD = d
				bestC = cIdx
			}
		}
		if assignments[i] != bestC {
			assignments[i] = bestC
			changed = true
		}
		distances[i] = bestD
	}
	return changed
}

func recalcularCentroides(points, centroids [][]float64, assignments []int) {
	k := len(centroids)
	dim := len(points[0])
	sums := make([][]float64, k)
	counts := make([]int, k)
	for c := 0; c < k; c++ {
		sums[c] = make([]float64, dim)
	}
	for i, p := range points {
		c := assignments[i]
		counts[c]++
		for d := 0; d < dim; d++ {
			sums[c][d] += p[d]
		}
	}
	for c := 0; c < k; c++ {
		if counts[c] == 0 {
			continue
		}
		inv := 1.0 / float64(counts[c])
		for d := 0; d < dim; d++ {
			centroids[c][d] = sums[c][d] * inv
		}
	}
}

func distEuclidiana(a, b []float64) float64 {
	var sum float64
	for i := range a {
		diff := a[i] - b[i]
		sum += diff * diff
	}
	return math.Sqrt(sum)
}

// TopTermosCluster extrai termos mais caracteristicos dentro de um cluster ponderando frequencia local vs global.
func TopTermosCluster(textos []string, assignments []int, clusterID int, topN int) []string {
	if topN <= 0 {
		topN = 5
	}
	localFreq := map[string]int{}
	globalFreq := map[string]int{}
	for i, txt := range textos {
		seen := map[string]bool{}
		for _, tok := range Tokenizar(txt) {
			if len(tok) < 3 || seen[tok] {
				continue
			}
			seen[tok] = true
			globalFreq[tok]++
			if assignments[i] == clusterID {
				localFreq[tok]++
			}
		}
	}
	type scoredTerm struct {
		term  string
		score float64
	}
	items := make([]scoredTerm, 0, len(localFreq))
	for term, lf := range localFreq {
		gf := globalFreq[term]
		score := float64(lf*lf) / float64(gf+1)
		items = append(items, scoredTerm{term: term, score: score})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].score != items[j].score {
			return items[i].score > items[j].score
		}
		return items[i].term < items[j].term
	})
	limit := topN
	if len(items) < limit {
		limit = len(items)
	}
	out := make([]string, limit)
	for i := 0; i < limit; i++ {
		out[i] = items[i].term
	}
	return out
}
