package dsa

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

type bstNode struct {
	key         int
	left, right *bstNode
}

func insertBST(root *bstNode, key int) *bstNode {
	if root == nil {
		return &bstNode{key: key}
	}
	if key < root.key {
		root.left = insertBST(root.left, key)
	} else {
		root.right = insertBST(root.right, key)
	}
	return root
}

func buildBST(values []int) *bstNode {
	var root *bstNode
	for _, v := range values {
		root = insertBST(root, v)
	}
	return root
}

func bstHeight(n *bstNode) int {
	if n == nil {
		return -1
	}
	l, r := bstHeight(n.left), bstHeight(n.right)
	if l > r {
		return l + 1
	}
	return r + 1
}

func bstComparisons(root *bstNode, key int) int {
	count := 0
	for root != nil {
		count++
		if key == root.key {
			return count
		}
		if key < root.key {
			root = root.left
		} else {
			root = root.right
		}
	}
	return count
}

func inorder(root *bstNode, out *[]int) {
	if root == nil {
		return
	}
	inorder(root.left, out)
	*out = append(*out, root.key)
	inorder(root.right, out)
}

func bstProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		n := pick(5, 8)
		values := rand.Perm(n)
		for i := range values {
			values[i]++
		}
		root := buildBST(values)
		return problem(
			fmt.Sprintf("Insira as chaves [%s] em uma árvore binária de busca vazia na ordem dada. Dê a altura da árvore resultante, contando arestas a partir da raiz.", nums(values)),
			num(bstHeight(root)),
			fmt.Sprintf("Cada chave é posicionada seguindo o invariante de ordenação a partir da raiz. O caminho mais longo da raiz até uma folha nesta árvore tem %d arestas, então a busca e a inserção custam no máximo %d comparações.", bstHeight(root), bstHeight(root)+1))

	case 2:
		n := pick(5, 8)
		values := rand.Perm(n)
		for i := range values {
			values[i]++
		}
		root := buildBST(values)
		key := pick(1, n)
		answer := bstComparisons(root, key)
		return problem(
			fmt.Sprintf("As chaves [%s] são inseridas em uma árvore binária de busca vazia em ordem. Quantas comparações de chaves uma busca por %d realiza?", nums(values), key),
			num(answer),
			fmt.Sprintf("A busca segue um único caminho da raiz até a folha, comparando em cada nó. A chave %d é encontrada após %d comparações, o que é a sua profundidade mais um. O pior caso é a altura mais um, não o número de nós.", key, answer))

	default:
		n := pick(5, 9)
		values := rand.Perm(n)
		for i := range values {
			values[i]++
		}
		root := buildBST(values)
		keys := make([]int, 0, n)
		inorder(root, &keys)
		twoChild := make([]int, 0)
		walkBST(root, func(nd *bstNode) {
			if nd.left != nil && nd.right != nil {
				twoChild = append(twoChild, nd.key)
			}
		})
		if len(twoChild) == 0 {
			return problem(
				fmt.Sprintf("As chaves [%s] são inseridas em uma árvore binária de busca vazia na ordem dada. Quantos nós têm tanto um filho à esquerda quanto um à direita?", nums(values)),
				"0",
				"A árvore é um caminho, então nenhum nó tem dois filhos. A remoção, portanto, usa apenas os casos de folha e de filho único, e a altura é o número de nós menos um.")
		}
		key := twoChild[rand.Intn(len(twoChild))]
		successor := 0
		for i, v := range keys {
			if v == key && i+1 < len(keys) {
				successor = keys[i+1]
				break
			}
		}
		return problem(
			fmt.Sprintf("Uma árvore binária de busca contém as chaves [%s]. Para remover o nó com chave %d, sua chave é substituída pelo seu sucessor em ordem e o sucessor é então removido. Dê o valor de substituição.", nums(keys), key),
			num(successor),
			fmt.Sprintf("O sucessor em ordem de %d é a menor chave maior que ele, que é o nó mais à esquerda de sua subárvore direita. Na lista em ordem ordenada [%s] esse valor é %d. O sucessor não tem filho à esquerda, então sua própria remoção é o caso fácil de filho único.", key, nums(keys), successor))
	}
}

func walkBST(n *bstNode, fn func(*bstNode)) {
	if n == nil {
		return
	}
	fn(n)
	walkBST(n.left, fn)
	walkBST(n.right, fn)
}

type avlNode struct {
	key         int
	height      int
	left, right *avlNode
}

func avlHeight(n *avlNode) int {
	if n == nil {
		return -1
	}
	return n.height
}

func avlUpdate(n *avlNode) {
	l, r := avlHeight(n.left), avlHeight(n.right)
	if l > r {
		n.height = l + 1
	} else {
		n.height = r + 1
	}
}

func rotateRight(y *avlNode) *avlNode {
	x := y.left
	y.left = x.right
	x.right = y
	avlUpdate(y)
	avlUpdate(x)
	return x
}

func rotateLeft(x *avlNode) *avlNode {
	y := x.right
	x.right = y.left
	y.left = x
	avlUpdate(x)
	avlUpdate(y)
	return y
}

func avlInsert(n *avlNode, key int) *avlNode {
	if n == nil {
		return &avlNode{key: key, height: 0}
	}
	if key < n.key {
		n.left = avlInsert(n.left, key)
	} else {
		n.right = avlInsert(n.right, key)
	}
	avlUpdate(n)
	balance := avlHeight(n.left) - avlHeight(n.right)
	if balance > 1 && key < n.left.key {
		return rotateRight(n)
	}
	if balance < -1 && key > n.right.key {
		return rotateLeft(n)
	}
	if balance > 1 && key > n.left.key {
		n.left = rotateLeft(n.left)
		return rotateRight(n)
	}
	if balance < -1 && key < n.right.key {
		n.right = rotateRight(n.right)
		return rotateLeft(n)
	}
	return n
}

func balancedProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		n := pick(7, 14)
		values := rand.Perm(n)
		for i := range values {
			values[i]++
		}
		var root *avlNode
		for _, v := range values {
			root = avlInsert(root, v)
		}
		bf := avlHeight(root.left) - avlHeight(root.right)
		if rand.Intn(2) == 0 {
			return problem(
				fmt.Sprintf("Insira as chaves [%s] em uma árvore AVL vazia na ordem dada. Dê o fator de balanceamento da raiz, definido como altura(esquerda) - altura(direita).", nums(values)),
				num(bf),
				fmt.Sprintf("O reparo da AVL mantém todo fator de balanceamento em {-1, 0, 1}. Após a última inserção a raiz tem fator de balanceamento %d, então nenhuma rotação é necessária na raiz.", bf))
		}
		return problem(
			fmt.Sprintf("Insira as chaves [%s] em uma árvore AVL vazia na ordem dada. Dê a altura final da árvore, contando arestas a partir da raiz.", nums(values)),
			num(root.height),
			fmt.Sprintf("As rotações da AVL mantêm a altura em %d para %d chaves. O invariante estrutural limita todo caminho da raiz até a folha, então a busca no pior caso é logarítmica.", root.height, n))

	case 2:
		// N(h) = N(h-1) + N(h-2) + 1, N(0)=1, N(1)=2.
		nodes := []int{1, 2}
		for h := 2; h <= 10; h++ {
			nodes = append(nodes, nodes[h-1]+nodes[h-2]+1)
		}
		h := pick(2, 9)
		return problem(
			fmt.Sprintf("Seja N(h) o número mínimo de nós em uma árvore AVL de altura h, com N(0) = 1 e N(1) = 2. Dê N(%d).", h),
			num(nodes[h]),
			fmt.Sprintf("As subárvores da raiz devem ser árvores AVL de alturas pelo menos h-1 e h-2, então N(h) = N(h-1) + N(h-2) + 1. Partindo de 1 e 2 obtém-se N(%d) = %d. A recorrência cresce como phi^h, e é por isso que a altura é O(log n).", h, nodes[h]))

	default:
		n := pick(7, 200)
		if rand.Intn(2) == 0 {
			answer := int(math.Floor(2 * math.Log2(float64(n+1))))
			return problem(
				fmt.Sprintf("Uma árvore rubro-negra contém n = %d chaves. Sua altura é no máximo 2 log2(n+1). Dê a maior altura inteira que esse limite permite.", n),
				num(answer),
				fmt.Sprintf("O limite é 2*log2(n+1) = 2*log2(%d) e o maior inteiro menor ou igual a esse valor é %d. As árvores rubro-negras trocam o balanceamento mais estrito da AVL por menos rotações, mantendo a altura logarítmica.", n+1, answer))
		}
		b := pick(2, 6)
		return problem(
			fmt.Sprintf("Uma árvore rubro-negra tem b = %d nós pretos em todo caminho da raiz até a folha. Entre dois nós pretos consecutivos em tal caminho, quantos nós vermelhos podem ocorrer no máximo?", b),
			"1",
			fmt.Sprintf("No máximo um. Dois nós vermelhos consecutivos colocariam um nó vermelho diretamente abaixo de um nó vermelho, o que o invariante rubro-negro proíbe. A altura preta b = %d controla o número de níveis pretos, não o número de nós vermelhos entre dois quaisquer deles.", b))
	}
}

func unionFindProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		n := pick(5, 8)
		parent := make([]int, n+1)
		for i := range parent {
			parent[i] = i
		}
		unions := pick(3, 6)
		pairs := make([][2]int, unions)
		for i := range pairs {
			x, y := pick(1, n), pick(1, n)
			if x == y {
				y = x%n + 1
			}
			pairs[i] = [2]int{x, y}
			// Naive union: attach the root of y under the root of x.
			rx, ry := ufFind(parent, x), ufFind(parent, y)
			if rx != ry {
				parent[ry] = rx
			}
		}
		answer := append([]int(nil), parent[1:]...)
		ops := make([]string, len(pairs))
		for i, p := range pairs {
			ops[i] = fmt.Sprintf("união(%d,%d)", p[0], p[1])
		}
		return tupleProblem(
			fmt.Sprintf("Uma estrutura de união e busca tem elementos de 1 a %d, inicialmente cada um sendo seu próprio pai. Aplique %s, onde união(x,y) liga a raiz de y sob a raiz de x. Dê o vetor de pais final para os elementos de 1 a %d, separados por vírgulas.", n, joinStrings(ops, ", "), n),
			nums(answer),
			fmt.Sprintf("Seguindo os ponteiros de pai obtém-se a floresta final %s. Dois elementos estão no mesmo conjunto exatamente quando find retorna a mesma raiz, que é o invariante da partição.", nums(answer)))

	case 2:
		n := pick(8, 200)
		return numericProblem(
			fmt.Sprintf("Uma estrutura de união e busca usa união por tamanho em n = %d elementos. Qual é a altura máxima possível de qualquer árvore na floresta?", n),
			num(floorLog2(n)),
			fmt.Sprintf("Uma árvore de altura h sob união por tamanho tem pelo menos 2^h nós, porque cada ligação anexa uma árvore não maior que a receptora. Com n = %d o maior h é floor(log2 n) = %d. Esta é uma altura no pior caso, antes da compressão de caminhos.", n, floorLog2(n)))

	default:
		k := pick(6, 12)
		if rand.Intn(2) == 0 {
			return numericProblem(
				fmt.Sprintf("Uma floresta de união e busca é uma única cadeia 1 -> 2 -> ... -> %d, com %d como raiz. Uma find(1) é realizada com compressão de caminhos. Quantos ponteiros de pai mudam?", k, k),
				num(k-2),
				fmt.Sprintf("A find percorre de 1 até %d e então faz todo nó no caminho, exceto a raiz e seu filho, apontar diretamente para %d. Isso muda os pais dos nós de 1 a %d, então %d ponteiros mudam. Esta única find é linear, mas o custo amortizado ao longo de uma sequência é quase constante.", k, k, k-2, k-2))
		}
		return numericProblem(
			fmt.Sprintf("Uma floresta de união e busca é uma única cadeia 1 -> 2 -> ... -> %d, com %d como raiz. Sem compressão de caminhos, quantos ponteiros de pai a find(1) segue antes de alcançar a raiz?", k, k),
			num(k-1),
			fmt.Sprintf("O percurso visita %d nós e segue %d arestas para alcançar a raiz. Sem compressão este pior caso pode se repetir em toda find, e é por isso que união por rank e compressão de caminhos são ambas necessárias para o limite amortizado de Ackermann inverso.", k, k-1))
	}
}

func ufFind(parent []int, x int) int {
	for parent[x] != x {
		x = parent[x]
	}
	return x
}
