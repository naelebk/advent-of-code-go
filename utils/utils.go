// Package utils : bibliotheque de fonctions pour l'Advent of Code, version Go de utils.rb
//
// Utilisation dans un jour (le module aoc est declare dans go.mod a la racine) :
//
//	import "aoc/utils"
//	input := utils.ReadLines("day01-input.txt")
package utils

import (
	"bufio"
	"cmp"
	"container/heap"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// CookiePath est l'emplacement du cookie de session de l'Advent of Code
const CookiePath = "/home/nael/Documents/AOC/.cookie.txt"

// Color est un code de couleur de terminal
type Color string

const (
	Red    Color = "\033[1;31m"
	Green  Color = "\033[1;32m"
	Yellow Color = "\033[1;33m"
	Blue   Color = "\033[1;34m"
	Cyan   Color = "\033[1;36m"
	Purple Color = "\033[1;35m"
	NC     Color = "\033[0m"
)

// Direction est un sens de decalage ou de rotation d'une grille
type Direction int

const (
	Left Direction = iota
	Right
	Up
	Down
)

// Number regroupe les types numeriques pour les fonctions generiques
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~float32 | ~float64
}

// Point est une coordonnee de grille : X = colonne, Y = ligne
type Point struct {
	X, Y int
}

func (p Point) String() string {
	return fmt.Sprintf("(%d, %d)", p.X, p.Y)
}

// PathResult est un chemin avec sa distance
type PathResult[T comparable] struct {
	Distance int
	Path     []T
}

func (r PathResult[T]) String() string {
	return fmt.Sprintf("{distance: %d, path: %s}", r.Distance, Inspect(r.Path))
}

// Graph est un graphe non pondere : noeud => ensemble de voisins
type Graph[T comparable] map[T]map[T]bool

// NewGraph cree un graphe vide
func NewGraph[T comparable]() Graph[T] {
	return Graph[T]{}
}

// AddEdge ajoute une arete (dans les deux sens sauf si directed)
func (g Graph[T]) AddEdge(a, b T, directed bool) {
	g.AddNode(a)
	g.AddNode(b)
	g[a][b] = true
	if !directed {
		g[b][a] = true
	}
}

// AddNode ajoute un noeud sans voisin s'il n'existe pas
func (g Graph[T]) AddNode(a T) {
	if g[a] == nil {
		g[a] = map[T]bool{}
	}
}

// Neighbors renvoie les voisins d'un noeud (map vide si inconnu)
func (g Graph[T]) Neighbors(a T) map[T]bool {
	return g[a]
}

// WeightedGraph est un graphe pondere : noeud => voisin => poids
type WeightedGraph[T comparable] map[T]map[T]int

// NewWeightedGraph cree un graphe pondere vide
func NewWeightedGraph[T comparable]() WeightedGraph[T] {
	return WeightedGraph[T]{}
}

// AddEdge ajoute une arete ponderee (dans les deux sens sauf si directed)
func (g WeightedGraph[T]) AddEdge(a, b T, weight int, directed bool) {
	g.AddNode(a)
	g.AddNode(b)
	g[a][b] = weight
	if !directed {
		g[b][a] = weight
	}
}

// AddNode ajoute un noeud sans voisin s'il n'existe pas
func (g WeightedGraph[T]) AddNode(a T) {
	if g[a] == nil {
		g[a] = map[T]int{}
	}
}

// Hash est une map generique
type Hash[K comparable, V any] map[K]V

// NewHash cree un hash vide : cles de type K, valeurs de type V
//
//	h := utils.NewHash[int, []string]()
//	h[1] = append(h[1], "a")
func NewHash[K comparable, V any]() Hash[K, V] {
	return Hash[K, V]{}
}

// Set est un ensemble generique (equivalent de Set en Ruby)
type Set[T comparable] map[T]struct{}

// NewSet cree un ensemble, eventuellement avec des elements de depart
//
//	s := utils.NewSet(1, 2, 3)
//	s.Add(4)
//	s.Has(2) // true
func NewSet[T comparable](items ...T) Set[T] {
	set := Set[T]{}
	set.Add(items...)
	return set
}

// Add ajoute des elements
func (s Set[T]) Add(items ...T) {
	for _, item := range items {
		s[item] = struct{}{}
	}
}

// Has indique si l'element est present
func (s Set[T]) Has(item T) bool {
	_, ok := s[item]
	return ok
}

// Remove retire un element (sans erreur s'il est absent)
func (s Set[T]) Remove(item T) {
	delete(s, item)
}

// Len renvoie le nombre d'elements
func (s Set[T]) Len() int {
	return len(s)
}

// Items renvoie les elements dans un ordre quelconque
func (s Set[T]) Items() []T {
	items := make([]T, 0, len(s))
	for item := range s {
		items = append(items, item)
	}
	return items
}

func (s Set[T]) String() string {
	parts := make([]string, 0, len(s))
	for item := range s {
		parts = append(parts, Inspect(item))
	}
	sort.Strings(parts)
	return "#<Set: {" + strings.Join(parts, ", ") + "}>"
}

// Queue est une file generique (premier entre, premier sorti)
type Queue[T any] struct {
	items []T
	head  int
}

// NewQueue cree une file, eventuellement avec des elements de depart
//
//	q := utils.NewQueue(start)
//	for !q.Empty() {
//		node, _ := q.Pop()
//		q.Push(voisin1, voisin2)
//	}
func NewQueue[T any](items ...T) *Queue[T] {
	return &Queue[T]{items: append([]T(nil), items...)}
}

// Push ajoute des elements a la fin de la file
func (q *Queue[T]) Push(items ...T) {
	q.items = append(q.items, items...)
}

// Pop retire et renvoie le premier element. Le booleen est faux si la file est vide
func (q *Queue[T]) Pop() (T, bool) {
	var zero T
	if q.head >= len(q.items) {
		return zero, false
	}
	item := q.items[q.head]
	q.items[q.head] = zero
	q.head++
	if q.head > 1024 && q.head*2 > len(q.items) {
		q.items = append([]T(nil), q.items[q.head:]...)
		q.head = 0
	}
	return item, true
}

// Peek renvoie le premier element sans le retirer
func (q *Queue[T]) Peek() (T, bool) {
	var zero T
	if q.head >= len(q.items) {
		return zero, false
	}
	return q.items[q.head], true
}

// Len renvoie le nombre d'elements dans la file
func (q *Queue[T]) Len() int {
	return len(q.items) - q.head
}

// Empty indique si la file est vide
func (q *Queue[T]) Empty() bool {
	return q.Len() == 0
}

func (q *Queue[T]) String() string {
	return Inspect(q.items[q.head:])
}

// Divers de base

// Die affiche un message d'erreur et arrete le programme
func Die(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}

func check(err error) {
	if err != nil {
		Die(err.Error())
	}
}

// MyPuts affiche un texte dans la couleur souhaitee
//
//	utils.MyPuts(utils.Green, "Hello world !")
func MyPuts(color Color, text string) {
	fmt.Printf("%s%s%s\n", color, text, NC)
}

// Time mesure le temps d'execution de la fonction et l'affiche
//
//	utils.Time(func() {
//		// le code a mesurer
//	})
func Time(f func()) {
	TimeLabeled("Execution", f)
}

// TimeLabeled est comme Time avec un libelle personnalise
func TimeLabeled(label string, f func()) {
	start := time.Now()
	f()
	fmt.Printf("%s%s: %s%.9f secondes%s\n", Yellow, label, Green, time.Since(start).Seconds(), NC)
}

// Debug affiche une valeur de debug en cyan
//
//	utils.Debug([]int{1, 2, 3}, "Array")
//	// affiche "Array : [1, 2, 3]"
func Debug(value any, label string) {
	MyPuts(Cyan, label+" : "+Inspect(value))
}

// Pmod est le modulo toujours positif (en Go -1 % 5 vaut -1)
func Pmod(a, m int) int {
	return ((a % m) + m) % m
}

// Lecture de fichiers

// ReadLines lit un fichier et renvoie ses lignes (sans retour a la ligne)
func ReadLines(path string) []string {
	file, err := os.Open(path)
	check(err)
	defer file.Close()
	var lines []string
	reader := bufio.NewReaderSize(file, 1<<20)
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			lines = append(lines, strings.TrimRight(line, "\r\n"))
		}
		if err == io.EOF {
			break
		}
		check(err)
	}
	return lines
}

// SplitFields decoupe une ligne selon sep. Avec " " les espaces multiples sont
// ignores, sinon les champs vides de fin sont supprimes (comme split en Ruby)
func SplitFields(line, sep string) []string {
	if sep == " " {
		return strings.Fields(line)
	}
	parts := strings.Split(line, sep)
	for len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	return parts
}

// ToInts convertit des mots en entiers
func ToInts(words []string) []int {
	result := make([]int, 0, len(words))
	for _, word := range words {
		n, err := strconv.Atoi(strings.TrimSpace(word))
		check(err)
		result = append(result, n)
	}
	return result
}

var intRegex = regexp.MustCompile(`-?\d+`)

// ParseInts extrait tous les entiers d'une ligne
//
//	utils.ParseInts("a 12 b -5 c 7")
//	// => [12 -5 7]
func ParseInts(line string) []int {
	var result []int
	for _, match := range intRegex.FindAllString(line, -1) {
		n, _ := strconv.Atoi(match)
		result = append(result, n)
	}
	return result
}

// ReadNumbers lit un fichier d'entiers, un par ligne
func ReadNumbers(path string) []int {
	return ToInts(ReadLines(path))
}

// ReadNumbersSep lit un fichier d'entiers, plusieurs par ligne separes par sep
//
//	// fichier : 1,2 puis 3,4
//	utils.ReadNumbersSep("pairs.txt", ",")
//	// => [[1 2] [3 4]]
func ReadNumbersSep(path, sep string) [][]int {
	var rows [][]int
	for _, line := range ReadLines(path) {
		rows = append(rows, ToInts(SplitFields(line, sep)))
	}
	return rows
}

// ReadTwoColumns lit un fichier de 2 colonnes d'entiers separees par sep
//
//	// fichier : "1 4" puis "2 5"
//	left, right := utils.ReadTwoColumns("pairs.txt", " ")
//	// left => [1 2], right => [4 5]
func ReadTwoColumns(path, sep string) (left, right []int) {
	for _, line := range ReadLines(path) {
		cols := ToInts(SplitFields(line, sep))
		left = append(left, cols[0])
		right = append(right, cols[1])
	}
	return left, right
}

// ReadColumns lit un fichier de plusieurs colonnes separees par sep et renvoie
// les colonnes (le fichier est transpose). Les mots restent des chaines
//
//	// fichier : "12 3" puis "45 6"
//	utils.ReadColumns("cols.txt", " ")
//	// => [[12 45] [3 6]]
func ReadColumns(path, sep string) [][]string {
	var rows [][]string
	for _, line := range ReadLines(path) {
		rows = append(rows, SplitFields(line, sep))
	}
	if len(rows) == 0 {
		return nil
	}
	columns := make([][]string, len(rows[0]))
	for _, row := range rows {
		for c := range columns {
			columns[c] = append(columns[c], row[c])
		}
	}
	return columns
}

// ReadMatrix lit un fichier comme une grille de caracteres, grille[ligne][colonne]
func ReadMatrix(path string) [][]byte {
	lines := ReadLines(path)
	grid := make([][]byte, len(lines))
	for i, line := range lines {
		grid[i] = []byte(line)
	}
	return grid
}

// ReadIntMatrix lit un fichier comme une grille de chiffres
func ReadIntMatrix(path string) [][]int {
	lines := ReadLines(path)
	grid := make([][]int, len(lines))
	for i, line := range lines {
		grid[i] = Digits(line)
	}
	return grid
}

// ReadCSV lit un CSV simple
func ReadCSV(path, sep string) [][]string {
	var rows [][]string
	for _, line := range ReadLines(path) {
		rows = append(rows, strings.Split(line, sep))
	}
	return rows
}

// ReadBlocks decoupe un fichier en blocs de lignes separes par des lignes vides.
// Les blocs vides (plusieurs lignes vides d'affilee) sont ignores
//
//	// fichier : "A", "", "B", "C"
//	utils.ReadBlocks("blocks.txt")
//	// => [[A] [B C]]
func ReadBlocks(path string) [][]string {
	var blocks [][]string
	var current []string
	for _, line := range ReadLines(path) {
		if line == "" {
			if len(current) > 0 {
				blocks = append(blocks, current)
			}
			current = nil
		} else {
			current = append(current, line)
		}
	}
	if len(current) > 0 {
		blocks = append(blocks, current)
	}
	return blocks
}

// ReadKeyValues transforme un fichier "cle:valeur" en map
func ReadKeyValues(path, sep string) map[string]string {
	result := map[string]string{}
	for _, line := range ReadLines(path) {
		parts := strings.SplitN(line, sep, 2)
		if len(parts) == 2 {
			result[parts[0]] = parts[1]
		} else {
			result[parts[0]] = ""
		}
	}
	return result
}

// ReadIntList lit une liste d'entiers separes par sep sur la premiere ligne
func ReadIntList(path, sep string) []int {
	return ToInts(SplitFields(ReadLines(path)[0], sep))
}

// ReadCoordinates lit des coordonnees "x,y", une par ligne
func ReadCoordinates(path, sep string) []Point {
	var points []Point
	for _, line := range ReadLines(path) {
		n := ToInts(SplitFields(line, sep))
		points = append(points, Point{n[0], n[1]})
	}
	return points
}

// Tableaux et listes

// Sum calcule la somme d'une liste
func Sum[T Number](list []T) T {
	var total T
	for _, v := range list {
		total += v
	}
	return total
}

// Product calcule le produit d'une liste (1 pour une liste vide)
func Product[T Number](list []T) T {
	var total T = 1
	for _, v := range list {
		total *= v
	}
	return total
}

// CountOccurrences compte les occurrences de chaque element
//
//	utils.CountOccurrences([]string{"a", "b", "a"})
//	// => map[a:2 b:1]
func CountOccurrences[T comparable](items []T) map[T]int {
	counts := map[T]int{}
	for _, item := range items {
		counts[item]++
	}
	return counts
}

// Untally est la fonction inverse de CountOccurrences (l'ordre n'est pas garanti)
func Untally[T comparable](counts map[T]int) []T {
	var list []T
	for item, n := range counts {
		for i := 0; i < n; i++ {
			list = append(list, item)
		}
	}
	return list
}

// UniqCount renvoie le nombre d'elements distincts
func UniqCount[T comparable](items []T) int {
	return len(CountOccurrences(items))
}

// Chunks decoupe une liste en sous-listes de taille fixe
//
//	utils.Chunks([]int{1, 2, 3, 4, 5}, 2)
//	// => [[1 2] [3 4] [5]]
func Chunks[T any](list []T, size int) [][]T {
	var result [][]T
	for i := 0; i < len(list); i += size {
		end := i + size
		if end > len(list) {
			end = len(list)
		}
		result = append(result, list[i:end])
	}
	return result
}

// SlidingWindow renvoie toutes les fenetres consecutives de taille fixe
//
//	utils.SlidingWindow([]int{1, 2, 3, 4}, 2)
//	// => [[1 2] [2 3] [3 4]]
func SlidingWindow[T any](list []T, size int) [][]T {
	var result [][]T
	for i := 0; i+size <= len(list); i++ {
		result = append(result, list[i:i+size])
	}
	return result
}

// Permutations renvoie toutes les permutations d'une liste
func Permutations[T any](list []T) [][]T {
	var result [][]T
	used := make([]bool, len(list))
	current := make([]T, 0, len(list))
	var build func()
	build = func() {
		if len(current) == len(list) {
			result = append(result, append([]T(nil), current...))
			return
		}
		for i := range list {
			if used[i] {
				continue
			}
			used[i] = true
			current = append(current, list[i])
			build()
			current = current[:len(current)-1]
			used[i] = false
		}
	}
	build()
	return result
}

// Combinations renvoie toutes les combinaisons de size elements (sans ordre, sans repetition)
func Combinations[T any](list []T, size int) [][]T {
	var result [][]T
	current := make([]T, 0, size)
	var build func(start int)
	build = func(start int) {
		if len(current) == size {
			result = append(result, append([]T(nil), current...))
			return
		}
		for i := start; i < len(list); i++ {
			current = append(current, list[i])
			build(i + 1)
			current = current[:len(current)-1]
		}
	}
	build(0)
	return result
}

// LoopNLevelsFull itere sur toutes les combinaisons d'indices i0 < i1 < ... < i(levels-1)
// dans [start, n), avec au moins step d'ecart entre deux indices consecutifs.
// Le tableau passe a f est reutilise : il faut le copier pour le garder
//
//	utils.LoopNLevelsFull(5, 3, 0, 1, func(indices []int) {
//		fmt.Println(indices[0], indices[1], indices[2])
//	})
//	// (0,1,2), (0,1,3), (0,1,4), (0,2,3), ... (2,3,4)
func LoopNLevelsFull(n, levels, start, step int, f func(indices []int)) {
	if levels < 1 {
		Die("Au moins 1 niveau est requis !")
	}
	if step < 1 {
		Die("step >= 1 !!!")
	}
	if start >= n {
		Die("start < n !!!")
	}
	minN := start + (levels-1)*step
	if n <= minN {
		Die(fmt.Sprintf("n doit valoir au moins %d pour %d niveaux avec un step de %d", minN+1, levels, step))
	}
	buffer := make([]int, levels)
	var generate func(remaining, currentStart, depth int)
	generate = func(remaining, currentStart, depth int) {
		if remaining == 0 {
			f(buffer)
			return
		}
		maxI := n - (remaining-1)*step
		for i := currentStart; i < maxI; i++ {
			buffer[depth] = i
			generate(remaining-1, i+step, depth+1)
		}
	}
	generate(levels, start, 0)
}

// LoopNLevels est comme LoopNLevelsFull avec start = 0 et step = 1
func LoopNLevels(n, levels int, f func(indices []int)) {
	LoopNLevelsFull(n, levels, 0, 1, f)
}

// Entry est une paire cle / valeur d'une map
type Entry[K comparable, V any] struct {
	Key   K
	Value V
}

// SortMap trie une map selon un critere personnalise et renvoie la liste des
// paires triees. less(a, b) doit renvoyer vrai si a doit etre place avant b.
// Le tri est stable, mais l'ordre de depart d'une map est aleatoire : si deux
// paires sont "egales" pour less, ajoute un critere de departage (par exemple
// sur la cle) pour avoir un resultat reproductible
//
//	counts := map[string]int{"a": 2, "b": 5, "c": 1}
//	// par valeur decroissante, puis par cle croissante
//	sorted := utils.SortMap(counts, func(x, y utils.Entry[string, int]) bool {
//		if x.Value != y.Value {
//			return x.Value > y.Value
//		}
//		return x.Key < y.Key
//	})
//	// sorted[0].Key => "b", sorted[0].Value => 5
func SortMap[K comparable, V any](m map[K]V, less func(a, b Entry[K, V]) bool) []Entry[K, V] {
	entries := make([]Entry[K, V], 0, len(m))
	for k, v := range m {
		entries = append(entries, Entry[K, V]{k, v})
	}
	sort.SliceStable(entries, func(i, j int) bool { return less(entries[i], entries[j]) })
	return entries
}

// Keys renvoie les cles d'une map (ordre non garanti)
func Keys[K comparable, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// Values renvoie les valeurs d'une map (ordre non garanti)
func Values[K comparable, V any](m map[K]V) []V {
	values := make([]V, 0, len(m))
	for _, v := range m {
		values = append(values, v)
	}
	return values
}

// MaxBy renvoie l'element de la liste dont f(element) est le plus grand (comme
// max_by en Ruby). En cas d'egalite, le premier rencontre est renvoye. Le
// booleen est faux si la liste est vide
//
//	mots := []string{"a", "abc", "ab"}
//	mot, _ := utils.MaxBy(mots, func(s string) int { return len(s) })
//	// => "abc"
func MaxBy[T any, K cmp.Ordered](list []T, f func(T) K) (T, bool) {
	var best T
	if len(list) == 0 {
		return best, false
	}
	best = list[0]
	bestKey := f(best)
	for _, item := range list[1:] {
		if k := f(item); k > bestKey {
			best, bestKey = item, k
		}
	}
	return best, true
}

// MinBy est comme MaxBy avec le plus petit (min_by en Ruby)
func MinBy[T any, K cmp.Ordered](list []T, f func(T) K) (T, bool) {
	var best T
	if len(list) == 0 {
		return best, false
	}
	best = list[0]
	bestKey := f(best)
	for _, item := range list[1:] {
		if k := f(item); k < bestKey {
			best, bestKey = item, k
		}
	}
	return best, true
}

func Select[T any](list []T, keep func(T) bool) []T {
	var result []T
	for _, item := range list {
		if keep(item) {
			result = append(result, item)
		}
	}
	return result
}

func Reject[T any](list []T, drop func(T) bool) []T {
	return Select(list, func(item T) bool { return !drop(item) })
}

// Mathematiques

// Gcd calcule le PGCD
func Gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

// Lcm calcule le PPCM
func Lcm(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}
	return a / Gcd(a, b) * b
}

// Abs renvoie la valeur absolue
func Abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

// Manhattan calcule la distance de Manhattan entre deux points
func Manhattan(p1, p2 Point) int {
	return Abs(p1.X-p2.X) + Abs(p1.Y-p2.Y)
}

// Euclidean calcule la distance euclidienne entre deux points
func Euclidean(p1, p2 Point) float64 {
	dx := float64(p1.X - p2.X)
	dy := float64(p1.Y - p2.Y)
	return math.Sqrt(dx*dx + dy*dy)
}

// Chaines

// Digits renvoie les chiffres d'une chaine
//
//	utils.Digits("123")
//	// => [1 2 3]
func Digits(text string) []int {
	result := make([]int, 0, len(text))
	for i := 0; i < len(text); i++ {
		result = append(result, int(text[i]-'0'))
	}
	return result
}

// CharCount compte les occurrences de chaque caractere
func CharCount(text string) map[string]int {
	counts := map[string]int{}
	for _, c := range text {
		counts[string(c)]++
	}
	return counts
}

// RotateString fait une rotation circulaire d'une chaine vers la gauche
//
//	utils.RotateString("abc", 1)
//	// => "bca"
func RotateString(text string, n int) string {
	if len(text) == 0 {
		return text
	}
	shift := Pmod(n, len(text))
	return text[shift:] + text[:shift]
}

// Grilles et coordonnees

// Neighbors4 renvoie les 4 voisins directs (gauche, droite, haut, bas)
func Neighbors4(x, y int) []Point {
	return []Point{{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}}
}

// Neighbors8 renvoie les 8 voisins, diagonales comprises
func Neighbors8(x, y int) []Point {
	var result []Point
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			if dx != 0 || dy != 0 {
				result = append(result, Point{x + dx, y + dy})
			}
		}
	}
	return result
}

// InBounds est vrai si la coordonnee est dans les bornes
func InBounds(x, y, width, height int) bool {
	return x >= 0 && y >= 0 && x < width && y < height
}

// GridSize renvoie la hauteur et la largeur d'une grille
func GridSize[T any](grid [][]T) (height, width int) {
	if len(grid) == 0 {
		return 0, 0
	}
	return len(grid), len(grid[0])
}

// DeepCloneGrid fait une copie complete d'une grille
func DeepCloneGrid[T any](grid [][]T) [][]T {
	clone := make([][]T, len(grid))
	for i, row := range grid {
		clone[i] = append([]T(nil), row...)
	}
	return clone
}

// TransposeGrid transpose une grille (inverse lignes et colonnes)
func TransposeGrid[T any](grid [][]T) [][]T {
	height, width := GridSize(grid)
	result := make([][]T, width)
	for x := 0; x < width; x++ {
		result[x] = make([]T, height)
		for y := 0; y < height; y++ {
			result[x][y] = grid[y][x]
		}
	}
	return result
}

// ShiftGrid decale circulairement toutes les cases d'une grille dans une direction.
// Ce qui sort d'un cote reapparait de l'autre. Une nouvelle grille est renvoyee
//
//	// grille 123 / 456 / 789, decalage de 1 vers la droite
//	//   312
//	//   645
//	//   978
//	utils.ShiftGrid(grid, 1, utils.Right)
func ShiftGrid[T any](grid [][]T, n int, direction Direction) [][]T {
	height, width := GridSize(grid)
	result := DeepCloneGrid(grid)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			ny, nx := y, x
			switch direction {
			case Right:
				nx = Pmod(x+n, width)
			case Left:
				nx = Pmod(x-n, width)
			case Down:
				ny = Pmod(y+n, height)
			default:
				ny = Pmod(y-n, height)
			}
			result[ny][nx] = grid[y][x]
		}
	}
	return result
}

// RotateRings fait tourner les anneaux concentriques d'une grille (le bord, puis
// la couche interieure, ...). Chaque case avance de n positions le long de son
// anneau. Left tourne dans le sens inverse des aiguilles d'une montre, Right dans
// le sens des aiguilles. layers limite le nombre de couches (-1 pour toutes)
//
//	// grille 123 / 456 / 789, rotation de 1 vers la gauche
//	//   236
//	//   159
//	//   478
//	utils.RotateRings(grid, 1, utils.Left, -1)
func RotateRings[T any](grid [][]T, n int, direction Direction, layers int) [][]T {
	if direction != Left && direction != Right {
		Die("direction inconnue : seulement Left ou Right")
	}
	height, width := GridSize(grid)
	result := DeepCloneGrid(grid)
	maxLayers := min(height, width) / 2
	count := maxLayers
	if layers >= 0 {
		count = min(layers, maxLayers)
	}
	for k := 0; k < count; k++ {
		top, bottom, left, right := k, height-1-k, k, width-1-k
		var coords []Point
		for y := top; y < bottom; y++ {
			coords = append(coords, Point{left, y})
		}
		for x := left; x < right; x++ {
			coords = append(coords, Point{x, bottom})
		}
		for y := bottom; y > top; y-- {
			coords = append(coords, Point{right, y})
		}
		for x := right; x > left; x-- {
			coords = append(coords, Point{x, top})
		}
		size := len(coords)
		for j := 0; j < size; j++ {
			source := Pmod(j+n, size)
			if direction == Left {
				source = Pmod(j-n, size)
			}
			from, to := coords[source], coords[j]
			result[to.Y][to.X] = grid[from.Y][from.X]
		}
	}
	return result
}

// ExpandRows duplique les lignes indiquees (une copie juste en dessous)
func ExpandRows[T any](grid [][]T, rows []int) [][]T {
	set := toSet(rows)
	var result [][]T
	for y, row := range grid {
		result = append(result, append([]T(nil), row...))
		if set[y] {
			result = append(result, append([]T(nil), row...))
		}
	}
	return result
}

// ExpandCols duplique les colonnes indiquees (une copie juste a droite)
func ExpandCols[T any](grid [][]T, cols []int) [][]T {
	set := toSet(cols)
	result := make([][]T, len(grid))
	for y, row := range grid {
		for x, cell := range row {
			result[y] = append(result[y], cell)
			if set[x] {
				result[y] = append(result[y], cell)
			}
		}
	}
	return result
}

func toSet(values []int) map[int]bool {
	set := map[int]bool{}
	for _, v := range values {
		set[v] = true
	}
	return set
}

// EachNeighbor parcourt les voisins valides de la case (i, j) (i = ligne, j = colonne).
// f recoit la ligne, la colonne et le caractere du voisin
//
//	utils.EachNeighbor(grid, 1, 1, false, func(ni, nj int, cell byte) {
//		fmt.Println(ni, nj, string(cell))
//	})
func EachNeighbor(grid [][]byte, i, j int, diagonal bool, f func(ni, nj int, cell byte)) {
	height, width := GridSize(grid)
	deltas := Neighbors4(0, 0)
	if diagonal {
		deltas = Neighbors8(0, 0)
	}
	for _, d := range deltas {
		ni, nj := i+d.Y, j+d.X
		if InBounds(nj, ni, width, height) {
			f(ni, nj, grid[ni][nj])
		}
	}
}

// PrintGrid affiche une grille de caracteres
func PrintGrid(grid [][]byte) {
	for _, row := range grid {
		fmt.Println(string(row))
	}
}

// FindInGrid renvoie la premiere occurrence d'un caractere (parcours ligne par
// ligne). Attention : le Point est (X = colonne, Y = ligne), alors que la
// version Ruby renvoyait [ligne, colonne]
func FindInGrid(value byte, grid [][]byte) (Point, bool) {
	for y, row := range grid {
		for x, cell := range row {
			if cell == value {
				return Point{x, y}, true
			}
		}
	}
	return Point{}, false
}

// FindAllInGrid renvoie toutes les occurrences d'un caractere
func FindAllInGrid(value byte, grid [][]byte) []Point {
	var found []Point
	for y, row := range grid {
		for x, cell := range row {
			if cell == value {
				found = append(found, Point{x, y})
			}
		}
	}
	return found
}

func isDigitByte(c byte) bool {
	return c >= '0' && c <= '9'
}

// ExtractNumberFromCoordinateInGrid lit le nombre dont un chiffre se trouve en
// (x, y), en etendant vers la gauche et vers la droite
//
//	// ligne "..456.." : un chiffre en x = 3
//	utils.ExtractNumberFromCoordinateInGrid(grid, 3, 0)
//	// => 456
func ExtractNumberFromCoordinateInGrid(grid [][]byte, x, y int) int {
	start := x
	for start > 0 && isDigitByte(grid[y][start-1]) {
		start--
	}
	end := start
	for end < len(grid[y]) && isDigitByte(grid[y][end]) {
		end++
	}
	n, _ := strconv.Atoi(string(grid[y][start:end]))
	return n
}

// FloodFill parcourt la zone connexe autour de start (4 directions). Si passable
// est nil, une case est franchissable si ce n'est pas un '#'. Renvoie les points visites
func FloodFill(grid [][]byte, start Point, passable func(cell byte) bool) map[Point]bool {
	visited := map[Point]bool{}
	height, width := GridSize(grid)
	toVisit := []Point{start}
	for len(toVisit) > 0 {
		current := toVisit[len(toVisit)-1]
		toVisit = toVisit[:len(toVisit)-1]
		if !InBounds(current.X, current.Y, width, height) || visited[current] {
			continue
		}
		cell := grid[current.Y][current.X]
		if passable == nil && cell == '#' || passable != nil && !passable(cell) {
			continue
		}
		visited[current] = true
		for _, next := range Neighbors4(current.X, current.Y) {
			if !visited[next] {
				toVisit = append(toVisit, next)
			}
		}
	}
	return visited
}

// Divers

// BinaryToInt convertit une chaine binaire en entier
func BinaryToInt(text string) int {
	n, err := strconv.ParseInt(text, 2, 64)
	check(err)
	return int(n)
}

// IntToBinary convertit un entier en binaire, complete par des 0 a gauche si size > 0
//
//	utils.IntToBinary(5, 4)
//	// => "0101"
func IntToBinary(n, size int) string {
	text := strconv.FormatInt(int64(n), 2)
	negative := strings.HasPrefix(text, "-")
	text = strings.TrimPrefix(text, "-")
	if len(text) < size {
		text = strings.Repeat("0", size-len(text)) + text
	}
	if negative {
		return "-" + text
	}
	return text
}

// GetHexaToBinaryHash renvoie la table des chiffres hexadecimaux vers leur ecriture binaire sur 4 bits
func GetHexaToBinaryHash() map[string]string {
	result := map[string]string{}
	for i, c := range "0123456789ABCDEF" {
		result[string(c)] = IntToBinary(i, 4)
	}
	return result
}

var singleDigitRegex = regexp.MustCompile(`^-?[0-9]$`)
var digitRegex = regexp.MustCompile(`^[+-]?[0-9]+$`)

// IsSingleDigit est vrai si la chaine est un seul chiffre (avec un signe moins eventuel)
func IsSingleDigit(ch string) bool {
	return singleDigitRegex.MatchString(ch)
}

// IsDigit est vrai si la chaine est un nombre entier (signe eventuel)
//
//	utils.IsDigit("-1") // true
//	utils.IsDigit("1z") // false
func IsDigit(text string) bool {
	return digitRegex.MatchString(strings.TrimSpace(text))
}

// Graphes

// GridToGraph convertit une grille en graphe : chaque case franchissable est un
// noeud Point relie a ses 4 voisins franchissables. Si passable est nil, '#' est un mur
func GridToGraph(grid [][]byte, passable func(cell byte) bool) Graph[Point] {
	ok := func(c byte) bool {
		if passable == nil {
			return c != '#'
		}
		return passable(c)
	}
	graph := NewGraph[Point]()
	height, width := GridSize(grid)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if !ok(grid[y][x]) {
				continue
			}
			graph.AddNode(Point{x, y})
			for _, next := range Neighbors4(x, y) {
				if InBounds(next.X, next.Y, width, height) && ok(grid[next.Y][next.X]) {
					graph.AddEdge(Point{x, y}, next, true)
				}
			}
		}
	}
	return graph
}

// MatrixToGraph convertit une grille en graphe, avec une notion de mur choisie par
// passable (nil : tout est franchissable) et des sorties a sens unique via
// directions : fonction caractere => liste de decalages (dx, dy) autorises depuis
// cette case (nil : 4 ou 8 voisins selon diagonal). Utile pour les pentes
//
//	// pentes a sens unique, comme AoC 2023 jour 23
//	graph := utils.MatrixToGraph(grid, false, func(c byte) bool { return c != '#' }, func(c byte) []utils.Point {
//		switch c {
//		case '>':
//			return []utils.Point{{1, 0}}
//		case '<':
//			return []utils.Point{{-1, 0}}
//		case 'v':
//			return []utils.Point{{0, 1}}
//		case '^':
//			return []utils.Point{{0, -1}}
//		}
//		return utils.Neighbors4(0, 0)
//	})
func MatrixToGraph(matrix [][]byte, diagonal bool, passable func(cell byte) bool, directions func(cell byte) []Point) Graph[Point] {
	graph := NewGraph[Point]()
	height, width := GridSize(matrix)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if passable != nil && !passable(matrix[y][x]) {
				continue
			}
			graph.AddNode(Point{x, y})
			var deltas []Point
			switch {
			case directions != nil:
				deltas = directions(matrix[y][x])
			case diagonal:
				deltas = Neighbors8(0, 0)
			default:
				deltas = Neighbors4(0, 0)
			}
			for _, d := range deltas {
				nx, ny := x+d.X, y+d.Y
				if !InBounds(nx, ny, width, height) {
					continue
				}
				if passable != nil && !passable(matrix[ny][nx]) {
					continue
				}
				graph.AddEdge(Point{x, y}, Point{nx, ny}, true)
			}
		}
	}
	return graph
}

// IntMatrixToGraph convertit une grille de chiffres en graphe pondere : le poids
// d'une arete est la valeur de la case d'arrivee (grille de risque)
func IntMatrixToGraph(matrix [][]int, diagonal bool) WeightedGraph[Point] {
	graph := NewWeightedGraph[Point]()
	height, width := GridSize(matrix)
	deltas := Neighbors4(0, 0)
	if diagonal {
		deltas = Neighbors8(0, 0)
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			graph.AddNode(Point{x, y})
			for _, d := range deltas {
				nx, ny := x+d.X, y+d.Y
				if InBounds(nx, ny, width, height) {
					graph.AddEdge(Point{x, y}, Point{nx, ny}, matrix[ny][nx], true)
				}
			}
		}
	}
	return graph
}

// BuildGraph construit un graphe de symboles a partir d'une grille de chaines, en
// reliant chaque case a ses 4 voisins. Les cases vides ("") sont ignorees.
// Suppose des symboles uniques par grille (sinon leurs voisins se cumulent)
func BuildGraph(grid [][]string) Graph[string] {
	graph := NewGraph[string]()
	height, width := GridSize(grid)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if grid[y][x] == "" {
				continue
			}
			graph.AddNode(grid[y][x])
			for _, d := range Neighbors4(x, y) {
				if InBounds(d.X, d.Y, width, height) && grid[d.Y][d.X] != "" {
					graph.AddEdge(grid[y][x], grid[d.Y][d.X], true)
				}
			}
		}
	}
	return graph
}

// ReadGraph lit une liste d'aretes "a-b" depuis un fichier (non dirige si directed est faux)
func ReadGraph(path, sep string, directed bool) Graph[string] {
	graph := NewGraph[string]()
	for _, line := range ReadLines(path) {
		parts := strings.Split(line, sep)
		graph.AddEdge(parts[0], parts[1], directed)
	}
	return graph
}

// PassableChars renvoie un critere de franchissement : seuls les caracteres de la liste sont permis
//
//	utils.BfsGridPath(grid, start, goal, utils.PassableChars(".oS"), false)
func PassableChars(allowed string) func(from, to byte) bool {
	return func(from, to byte) bool {
		return strings.IndexByte(allowed, to) >= 0
	}
}

type pqItem[T any] struct {
	priority int
	node     T
}

type priorityQueue[T any] []pqItem[T]

func (q priorityQueue[T]) Len() int           { return len(q) }
func (q priorityQueue[T]) Less(i, j int) bool { return q[i].priority < q[j].priority }
func (q priorityQueue[T]) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *priorityQueue[T]) Push(x any)        { *q = append(*q, x.(pqItem[T])) }
func (q *priorityQueue[T]) Pop() any {
	old := *q
	item := old[len(old)-1]
	*q = old[:len(old)-1]
	return item
}

func buildPath[T comparable](previous map[T]T, goal T) []T {
	path := []T{goal}
	for current := goal; ; {
		prev, ok := previous[current]
		if !ok {
			break
		}
		path = append(path, prev)
		current = prev
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}

// Dijkstra renvoie la distance minimale entre start et goal dans un graphe
// pondere, ou -1 si goal est inaccessible
//
//	graph := utils.NewWeightedGraph[string]()
//	graph.AddEdge("A", "B", 4, true)
//	graph.AddEdge("A", "C", 2, true)
//	graph.AddEdge("C", "B", 1, true)
//	graph.AddEdge("B", "D", 5, true)
//	utils.Dijkstra(graph, "A", "D")
//	// => 8 (A, C, B, D)
func Dijkstra[T comparable](graph WeightedGraph[T], start, goal T) int {
	if result, ok := DijkstraPath(graph, start, goal); ok {
		return result.Distance
	}
	return -1
}

// DijkstraPath est comme Dijkstra avec reconstruction du chemin. Le booleen est
// faux si goal est inaccessible
//
//	result, ok := utils.DijkstraPath(graph, "A", "D")
//	// result.Distance => 8, result.Path => [A C B D]
func DijkstraPath[T comparable](graph WeightedGraph[T], start, goal T) (PathResult[T], bool) {
	dist := map[T]int{start: 0}
	previous := map[T]T{}
	queue := &priorityQueue[T]{{0, start}}
	for queue.Len() > 0 {
		item := heap.Pop(queue).(pqItem[T])
		if item.priority > dist[item.node] {
			continue
		}
		if item.node == goal {
			return PathResult[T]{item.priority, buildPath(previous, goal)}, true
		}
		for next, w := range graph[item.node] {
			nd := item.priority + w
			if known, ok := dist[next]; !ok || nd < known {
				dist[next] = nd
				previous[next] = item.node
				heap.Push(queue, pqItem[T]{nd, next})
			}
		}
	}
	return PathResult[T]{}, false
}

// FullDijkstra renvoie la distance minimale depuis start vers tous les noeuds
// atteignables. Les noeuds non atteints sont absents de la map
//
//	utils.FullDijkstra(graph, "A")
//	// => map[A:0 B:3 C:2 D:8]
func FullDijkstra[T comparable](graph WeightedGraph[T], start T) map[T]int {
	dist := map[T]int{start: 0}
	queue := &priorityQueue[T]{{0, start}}
	for queue.Len() > 0 {
		item := heap.Pop(queue).(pqItem[T])
		if item.priority > dist[item.node] {
			continue
		}
		for next, w := range graph[item.node] {
			nd := item.priority + w
			if known, ok := dist[next]; !ok || nd < known {
				dist[next] = nd
				heap.Push(queue, pqItem[T]{nd, next})
			}
		}
	}
	return dist
}

// AstarPath est un A* : plus court chemin entre start et goal. heuristic(node, goal)
// doit etre inferieure ou egale a la vraie distance (nil donne Dijkstra).
// Le booleen est faux si aucun chemin n'existe
//
//	utils.AstarPath(graph, start, goal, func(n, g utils.Point) int { return utils.Manhattan(n, g) })
func AstarPath[T comparable](graph WeightedGraph[T], start, goal T, heuristic func(node, goal T) int) (PathResult[T], bool) {
	h := func(n T) int {
		if heuristic == nil {
			return 0
		}
		return heuristic(n, goal)
	}
	dist := map[T]int{start: 0}
	previous := map[T]T{}
	closed := map[T]bool{}
	queue := &priorityQueue[T]{{h(start), start}}
	for queue.Len() > 0 {
		item := heap.Pop(queue).(pqItem[T])
		if closed[item.node] {
			continue
		}
		if item.node == goal {
			return PathResult[T]{dist[goal], buildPath(previous, goal)}, true
		}
		closed[item.node] = true
		for next, w := range graph[item.node] {
			nd := dist[item.node] + w
			if known, ok := dist[next]; !ok || nd < known {
				dist[next] = nd
				previous[next] = item.node
				heap.Push(queue, pqItem[T]{nd + h(next), next})
			}
		}
	}
	return PathResult[T]{}, false
}

// Bfs renvoie la distance minimale entre start et goal (en nombre d'aretes), ou -1 si inaccessible
func Bfs[T comparable](graph Graph[T], start, goal T) int {
	if d, ok := BfsDistances(graph, start)[goal]; ok {
		return d
	}
	return -1
}

// BfsDistances renvoie la distance depuis start vers tous les noeuds atteignables
//
//	// 1 relie a 2 et 4, 2 relie a 3
//	utils.BfsDistances(graph, 1)
//	// => map[1:0 2:1 3:2 4:1]
func BfsDistances[T comparable](graph Graph[T], start T) map[T]int {
	dist := map[T]int{start: 0}
	queue := []T{start}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		for next := range graph[node] {
			if _, seen := dist[next]; !seen {
				dist[next] = dist[node] + 1
				queue = append(queue, next)
			}
		}
	}
	return dist
}

// BfsDistancesPath fait un BFS complet et renvoie le chemin depuis start vers chaque noeud atteignable
func BfsDistancesPath[T comparable](graph Graph[T], start T) map[T][]T {
	paths := map[T][]T{start: {start}}
	queue := []T{start}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		for next := range graph[node] {
			if _, seen := paths[next]; !seen {
				paths[next] = append(append([]T(nil), paths[node]...), next)
				queue = append(queue, next)
			}
		}
	}
	return paths
}

// BfsGridPath renvoie le plus court chemin entre deux points d'une grille (BFS,
// 4 directions, 8 si diagonal). Si passable est nil, une case est franchissable si
// ce n'est pas un '#'. Sinon passable recoit le caractere de depart et celui
// d'arrivee de chaque pas. Distance = nombre de pas. Le booleen est faux si aucun
// chemin n'existe
//
//	// denivele croissant de 1 au maximum
//	utils.BfsGridPath(grid, s, e, func(from, to byte) bool { return to-from <= 1 }, false)
func BfsGridPath(grid [][]byte, start, goal Point, passable func(from, to byte) bool, diagonal bool) (PathResult[Point], bool) {
	if start == goal {
		return PathResult[Point]{0, []Point{start}}, true
	}
	height, width := GridSize(grid)
	deltas := Neighbors4(0, 0)
	if diagonal {
		deltas = Neighbors8(0, 0)
	}
	previous := map[Point]Point{}
	visited := map[Point]bool{start: true}
	queue := []Point{start}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, d := range deltas {
			next := Point{current.X + d.X, current.Y + d.Y}
			if !InBounds(next.X, next.Y, width, height) || visited[next] {
				continue
			}
			from, to := grid[current.Y][current.X], grid[next.Y][next.X]
			if passable == nil && to == '#' || passable != nil && !passable(from, to) {
				continue
			}
			visited[next] = true
			previous[next] = current
			if next == goal {
				path := buildPath(previous, goal)
				return PathResult[Point]{len(path) - 1, path}, true
			}
			queue = append(queue, next)
		}
	}
	return PathResult[Point]{}, false
}

// AllShortestPaths renvoie tous les chemins les plus courts entre start et target
// (liste vide si target est inaccessible)
//
//	// A relie a B et C, B et C relies a D
//	utils.AllShortestPaths(graph, "A", "D")
//	// => [[A B D] [A C D]]
func AllShortestPaths[T comparable](graph Graph[T], start, target T) [][]T {
	dist := map[T]int{start: 0}
	preds := map[T][]T{}
	queue := []T{start}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		for next := range graph[node] {
			if _, seen := dist[next]; !seen {
				dist[next] = dist[node] + 1
				queue = append(queue, next)
			}
			if dist[next] == dist[node]+1 {
				preds[next] = append(preds[next], node)
			}
		}
	}
	if _, ok := dist[target]; !ok {
		return nil
	}
	var results [][]T
	reversed := []T{target}
	var walk func(node T)
	walk = func(node T) {
		if node == start {
			path := make([]T, len(reversed))
			for i, n := range reversed {
				path[len(reversed)-1-i] = n
			}
			results = append(results, path)
			return
		}
		for _, p := range preds[node] {
			reversed = append(reversed, p)
			walk(p)
			reversed = reversed[:len(reversed)-1]
		}
	}
	walk(target)
	return results
}

// AllPaths renvoie tous les chemins entre start et goal (DFS avec retour arriere).
// rule decide si un voisin peut etre ajoute au chemin en cours (voisin, chemin
// actuel). Si rule est nil, on ne repasse jamais par un noeud deja dans le chemin
func AllPaths[T comparable](graph Graph[T], start, goal T, rule func(node T, path []T) bool) [][]T {
	var results [][]T
	path := []T{start}
	onPath := map[T]bool{start: true}
	var walk func(node T)
	walk = func(node T) {
		if node == goal {
			results = append(results, append([]T(nil), path...))
			return
		}
		for next := range graph[node] {
			if rule == nil && onPath[next] || rule != nil && !rule(next, path) {
				continue
			}
			path = append(path, next)
			onPath[next] = true
			walk(next)
			onPath[next] = false
			path = path[:len(path)-1]
		}
	}
	walk(start)
	return results
}

// MaxClique renvoie la plus grande clique du graphe (Bron-Kerbosch avec pivot)
func MaxClique[T comparable](graph Graph[T]) []T {
	var best []T
	p := map[T]bool{}
	for node := range graph {
		p[node] = true
	}
	var bk func(r []T, p, x map[T]bool)
	bk = func(r []T, p, x map[T]bool) {
		if len(p) == 0 && len(x) == 0 {
			if len(r) > len(best) {
				best = append([]T(nil), r...)
			}
			return
		}
		var pivot T
		bestDeg := -1
		for _, set := range []map[T]bool{p, x} {
			for node := range set {
				if len(graph[node]) > bestDeg {
					bestDeg = len(graph[node])
					pivot = node
				}
			}
		}
		var candidates []T
		for node := range p {
			if !graph[pivot][node] {
				candidates = append(candidates, node)
			}
		}
		for _, node := range candidates {
			newP, newX := map[T]bool{}, map[T]bool{}
			for other := range p {
				if graph[node][other] {
					newP[other] = true
				}
			}
			for other := range x {
				if graph[node][other] {
					newX[other] = true
				}
			}
			bk(append(append([]T(nil), r...), node), newP, newX)
			delete(p, node)
			x[node] = true
		}
	}
	bk(nil, p, map[T]bool{})
	return best
}

// LongestPath renvoie le plus long chemin entre start et goal sans repasser deux
// fois par le meme noeud (DFS avec retour arriere), ou -1 s'il n'existe aucun
// chemin. A reserver aux petits graphes : sur une grille, compresse-la d'abord
// avec CompressGraph pour ne garder que les intersections
//
//	graph := utils.NewWeightedGraph[string]()
//	graph.AddEdge("A", "B", 5, true)
//	graph.AddEdge("A", "C", 2, true)
//	graph.AddEdge("B", "D", 3, true)
//	graph.AddEdge("C", "D", 9, true)
//	utils.LongestPath(graph, "A", "D")
//	// => 11 (A, C, D)
func LongestPath[T comparable](graph WeightedGraph[T], start, goal T) int {
	index := map[T]int{}
	register := func(node T) int {
		if i, ok := index[node]; ok {
			return i
		}
		index[node] = len(index)
		return index[node]
	}
	register(start)
	register(goal)
	for node, neighbors := range graph {
		register(node)
		for next := range neighbors {
			register(next)
		}
	}
	type edge struct{ to, weight int }
	edges := make([][]edge, len(index))
	for node, neighbors := range graph {
		for next, w := range neighbors {
			edges[index[node]] = append(edges[index[node]], edge{index[next], w})
		}
	}
	goalIndex := index[goal]
	visited := make([]bool, len(index))
	best := -1
	var walk func(node, dist int)
	walk = func(node, dist int) {
		if node == goalIndex {
			best = max(best, dist)
			return
		}
		visited[node] = true
		for _, e := range edges[node] {
			if !visited[e.to] {
				walk(e.to, dist+e.weight)
			}
		}
		visited[node] = false
	}
	walk(index[start], 0)
	return best
}

// LongestPathGrid renvoie le plus long chemin simple entre deux points d'une grille
// (une case n'est jamais visitee deux fois). Probleme NP-difficile : exploration
// exhaustive, donc tres lent sur les grandes grilles ouvertes. Distance contient
// le nombre de cases parcourues. Si prune est vrai, les branches d'ou l'arrivee
// n'est plus atteignable sont coupees. Le booleen est faux si aucun chemin n'existe
func LongestPathGrid(grid [][]byte, start, goal Point, wall byte, diagonal, prune bool) (PathResult[Point], bool) {
	height, width := GridSize(grid)
	if !InBounds(start.X, start.Y, width, height) || !InBounds(goal.X, goal.Y, width, height) {
		return PathResult[Point]{}, false
	}
	if grid[start.Y][start.X] == wall || grid[goal.Y][goal.X] == wall {
		return PathResult[Point]{}, false
	}
	if start == goal {
		return PathResult[Point]{1, []Point{start}}, true
	}
	deltas := Neighbors4(0, 0)
	if diagonal {
		deltas = Neighbors8(0, 0)
	}
	visited := make([][]bool, height)
	for y := range visited {
		visited[y] = make([]bool, width)
	}
	open := func(p Point) bool {
		return InBounds(p.X, p.Y, width, height) && grid[p.Y][p.X] != wall && !visited[p.Y][p.X]
	}
	reachable := func(from Point) bool {
		seen := map[Point]bool{from: true}
		queue := []Point{from}
		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]
			if current == goal {
				return true
			}
			for _, d := range deltas {
				next := Point{current.X + d.X, current.Y + d.Y}
				if open(next) && !seen[next] {
					seen[next] = true
					queue = append(queue, next)
				}
			}
		}
		return false
	}
	var path, bestPath []Point
	var walk func(current Point)
	walk = func(current Point) {
		if current == goal {
			if len(path) > len(bestPath) {
				bestPath = append([]Point(nil), path...)
			}
			return
		}
		if prune && !reachable(current) {
			return
		}
		for _, d := range deltas {
			next := Point{current.X + d.X, current.Y + d.Y}
			if !open(next) {
				continue
			}
			visited[next.Y][next.X] = true
			path = append(path, next)
			walk(next)
			path = path[:len(path)-1]
			visited[next.Y][next.X] = false
		}
	}
	visited[start.Y][start.X] = true
	path = []Point{start}
	walk(start)
	if bestPath == nil {
		return PathResult[Point]{}, false
	}
	return PathResult[Point]{len(bestPath), bestPath}, true
}

// CompressGraph compresse un graphe non pondere en ne gardant que les noeuds
// interessants : ceux de keep, plus toutes les intersections (3 voisins ou plus).
// Les couloirs entre deux intersections deviennent une seule arete ponderee par
// sa longueur. Indispensable avant LongestPath sur une grille
//
//	graph := utils.GridToGraph(grid, nil)
//	compressed := utils.CompressGraph(graph, start, goal)
//	utils.LongestPath(compressed, start, goal)
func CompressGraph[T comparable](graph Graph[T], keep ...T) WeightedGraph[T] {
	junctions := map[T]bool{}
	for node, neighbors := range graph {
		if len(neighbors) >= 3 {
			junctions[node] = true
		}
	}
	for _, node := range keep {
		junctions[node] = true
	}
	compressed := NewWeightedGraph[T]()
	for startNode := range junctions {
		compressed.AddNode(startNode)
		for firstStep := range graph[startNode] {
			prev, current, dist := startNode, firstStep, 1
			deadEnd := false
			for !junctions[current] {
				found := false
				var nextNode T
				for candidate := range graph[current] {
					if candidate != prev {
						nextNode, found = candidate, true
						break
					}
				}
				if !found {
					deadEnd = true
					break
				}
				prev, current = current, nextNode
				dist++
			}
			if !deadEnd {
				compressed.AddEdge(startNode, current, dist, true)
			}
		}
	}
	return compressed
}

// Affichage de n'importe quoi

// Inspect renvoie la representation texte de n'importe quelle valeur, facon Ruby
// (inspect) : chaines entre guillemets, listes [a, b], maps {"k" => v} (cles
// triees), structures avec String() utilisant cette methode
//
//	utils.Inspect([]string{"a", "b"})            // => ["a", "b"]
//	utils.Inspect(map[string]int{"a": 1})        // => {"a" => 1}
//	utils.Inspect(utils.Point{X: 1, Y: 2})       // => (1, 2)
func Inspect(v any) string {
	return format(reflect.ValueOf(v), true)
}

// ToS est comme Inspect, mais une chaine seule est renvoyee telle quelle
func ToS(v any) string {
	return format(reflect.ValueOf(v), false)
}

// Print affiche n'importe quoi sans retour a la ligne (comme print en Ruby)
func Print(values ...any) {
	for _, v := range values {
		fmt.Print(ToS(v))
	}
}

// Puts affiche chaque valeur suivie d'un retour a la ligne (comme puts en Ruby).
// Une liste (hors []byte) est affichee un element par ligne
func Puts(values ...any) {
	if len(values) == 0 {
		fmt.Println()
	}
	for _, v := range values {
		rv := reflect.ValueOf(v)
		if rv.IsValid() && (rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array) && rv.Type().Elem().Kind() != reflect.Uint8 {
			if rv.Len() == 0 {
				fmt.Println()
			}
			for i := 0; i < rv.Len(); i++ {
				Puts(rv.Index(i).Interface())
			}
			continue
		}
		fmt.Println(ToS(v))
	}
}

// P affiche Inspect de chaque valeur suivie d'un retour a la ligne (comme p en Ruby)
func P(values ...any) {
	for _, v := range values {
		fmt.Println(Inspect(v))
	}
}

func formatFloat(f float64) string {
	s := strconv.FormatFloat(f, 'g', -1, 64)
	if !strings.ContainsAny(s, ".eInN") {
		s += ".0"
	}
	return s
}

func format(v reflect.Value, quote bool) string {
	if !v.IsValid() {
		return "nil"
	}
	if v.CanInterface() {
		if s, ok := v.Interface().(fmt.Stringer); ok && (v.Kind() != reflect.Ptr || !v.IsNil()) {
			return s.String()
		}
	}
	switch v.Kind() {
	case reflect.String:
		if quote {
			return strconv.Quote(v.String())
		}
		return v.String()
	case reflect.Bool:
		return strconv.FormatBool(v.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return formatFloat(v.Float())
	case reflect.Interface, reflect.Ptr:
		if v.IsNil() {
			return "nil"
		}
		return format(v.Elem(), quote)
	case reflect.Slice, reflect.Array:
		if v.Type().Elem().Kind() == reflect.Uint8 {
			bytes := make([]byte, v.Len())
			for i := range bytes {
				bytes[i] = byte(v.Index(i).Uint())
			}
			if quote {
				return strconv.Quote(string(bytes))
			}
			return string(bytes)
		}
		parts := make([]string, v.Len())
		for i := range parts {
			parts[i] = format(v.Index(i), true)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case reflect.Map:
		type pair struct{ key, value string }
		pairs := make([]pair, 0, v.Len())
		iter := v.MapRange()
		for iter.Next() {
			pairs = append(pairs, pair{format(iter.Key(), true), format(iter.Value(), true)})
		}
		sort.Slice(pairs, func(i, j int) bool { return pairs[i].key < pairs[j].key })
		parts := make([]string, len(pairs))
		for i, p := range pairs {
			parts[i] = p.key + " => " + p.value
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case reflect.Struct:
		parts := make([]string, 0, v.NumField())
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				parts = append(parts, v.Type().Field(i).Name+": "+format(v.Field(i), true))
			}
		}
		return "#<" + v.Type().Name() + " " + strings.Join(parts, ", ") + ">"
	}
	return "#<" + v.Type().String() + ">"
}

// Fonctions specifiques a l'Advent of Code

// GetCookie recupere le cookie de session depuis le fichier .cookie.txt (premiere ligne)
func GetCookie() string {
	if _, err := os.Stat(CookiePath); err != nil {
		Die("Fichier .cookie.txt introuvable.")
	}
	lines := ReadLines(CookiePath)
	if len(lines) == 0 {
		Die("Fichier .cookie.txt vide.")
	}
	return strings.TrimSpace(lines[0])
}

// SubmitAnswer soumet une reponse a l'Advent of Code et affiche le resultat
//
//	cookie := utils.GetCookie()
//	utils.SubmitAnswer(2026, 1, 1, sum, cookie)
func SubmitAnswer(year, day, level int, answer any, cookie string) {
	endpoint := fmt.Sprintf("https://adventofcode.com/%d/day/%d/answer", year, day)
	form := url.Values{"level": {strconv.Itoa(level)}, "answer": {fmt.Sprint(answer)}}
	request, err := http.NewRequest("POST", endpoint, strings.NewReader(form.Encode()))
	check(err)
	request.Header.Set("Cookie", "session="+cookie)
	request.Header.Set("User-Agent", "go-program by Nael")
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := http.DefaultClient.Do(request)
	check(err)
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	check(err)
	MyPuts(Green, fmt.Sprintf("HTTP %d", response.StatusCode))
	ParseResponse(string(body))
}

// ParseResponse analyse la reponse HTML de l'Advent of Code et affiche le resultat en couleur
func ParseResponse(html string) {
	switch {
	case strings.Contains(html, "That's the right answer"):
		MyPuts(Green, "OK !")
	case strings.Contains(html, "That's not the right answer"):
		MyPuts(Red, "KO !")
		if strings.Contains(html, "too high") {
			MyPuts(Yellow, "Trop haut !")
		} else if strings.Contains(html, "too low") {
			MyPuts(Yellow, "Trop bas !")
		}
	case strings.Contains(html, "You gave an answer too recently"):
		MyPuts(Yellow, "Réponse donnée trop récemment ! Il faut attendre un peu.")
	case strings.Contains(html, "Did you already complete it"):
		MyPuts(Green, "Niveau déjà complété")
	default:
		MyPuts(Red, "Réponse inattendue...")
		fmt.Println(html[:min(500, len(html))])
	}
}
