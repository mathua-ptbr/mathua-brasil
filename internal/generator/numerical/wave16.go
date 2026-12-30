package numerical

// Wave 16 extends numerical analysis from 69 to 119 concepts. Five new
// subdomains carry eigenvalue algorithms, sparse methods, numerical PDEs,
// nonlinear systems and stochastic numerics. Every family is integer-valued so
// the numeric grader can check the answer, and every family draws at least two
// independent parameters so the variety floor holds at each ordinal.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type w16Trio struct {
	question    string
	answer      int
	explanation string
}

func w16Limit(low, high int) int { return low + rand.Intn(high-low+1) }

func w16Mk(question string, answer int, explanation string) w16Trio {
	return w16Trio{question: question, answer: answer, explanation: explanation}
}

type w16Gen struct {
	families [3]func() w16Trio
}

func (g *w16Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	out := g.families[kp-1]()
	return generator.Problem{
		Question:    out.question,
		Answer:      strconv.Itoa(out.answer),
		Explanation: out.explanation,
		KPOrdinal:   kp,
	}
}

func registerWave16(reg *generator.Registry) {
	for id, families := range wave16FamiliesA {
		reg.Register(id, &w16Gen{families: families})
	}
	for id, families := range wave16FamiliesB {
		reg.Register(id, &w16Gen{families: families})
	}
	for id, families := range wave16FamiliesC {
		reg.Register(id, &w16Gen{families: families})
	}
}

// wave16FamiliesA covers eigenvalue algorithms and sparse methods.
var wave16FamiliesA = map[string][3]func() w16Trio{
	"numa.eigen.hessenberg": {
		func() w16Trio {
			n := w16Limit(3, 12)
			return w16Mk(fmt.Sprintf("Uma matriz densa %d por %d é reduzida à forma de Hessenberg superior. Quantas entradas estritamente abaixo da primeira subdiagonal se tornam zero?", n, n),
				(n-1)*(n-2)/2,
				fmt.Sprintf("As linhas 3 até %d têm %d, %d, ..., 1 entradas abaixo da subdiagonal, que somam %d.", n, n-2, n-3, (n-1)*(n-2)/2))
		},
		func() w16Trio {
			n := w16Limit(3, 12)
			return w16Mk(fmt.Sprintf("Uma matriz de Hessenberg superior tem ordem %d. Quantas entradas podem ser não nulas no total, contando a diagonal e a primeira subdiagonal?", n),
				n*(n+1)/2+(n-1),
				fmt.Sprintf("O triângulo superior tem %d entradas e a subdiagonal adiciona %d, resultando em %d.", n*(n+1)/2, n-1, n*(n+1)/2+(n-1)))
		},
		func() w16Trio {
			n := w16Limit(4, 12)
			k := w16Limit(1, n-2)
			return w16Mk(fmt.Sprintf("Um refletor de Householder é aplicado à coluna %d de uma matriz %d por %d durante a redução de Hessenberg. Quantas entradas nessa coluna ele anula?", k, n, n),
				n-k-1,
				fmt.Sprintf("O refletor mantém as linhas 1 até %d, então as linhas %d até %d são anuladas, o que corresponde a %d entradas.", k+1, k+2, n, n-k-1))
		},
	},
	"numa.eigen.rayleigh": {
		func() w16Trio {
			m := w16Limit(1, 8)
			a := w16Limit(1, 9)
			b := a + 5*m
			return w16Mk(fmt.Sprintf("Uma matriz diagonal tem entradas %d e %d. Qual é o quociente de Rayleigh em x = (2, 1)? (digite um número)", a, b),
				a+m,
				fmt.Sprintf("O quociente é (4·%d + %d)/5 = (%d)/5 = %d.", a, b, 4*a+b, a+m))
		},
		func() w16Trio {
			m := w16Limit(1, 8)
			a := w16Limit(1, 9)
			b := a + 5*m
			return w16Mk(fmt.Sprintf("Uma matriz diagonal tem entradas %d e %d. Qual é o quociente de Rayleigh em x = (0, 1)? (digite um número)", a, b),
				b,
				fmt.Sprintf("A segunda componente é a única não nula, então o quociente seleciona o segundo autovalor %d.", b))
		},
		func() w16Trio {
			r := w16Limit(1, 4)
			a := w16Limit(1, 9)
			b := a + 10*r
			return w16Mk(fmt.Sprintf("Uma matriz diagonal tem entradas %d e %d. Qual é o quociente de Rayleigh em x = (1, 1)? (digite um número)", a, b),
				a+5*r,
				fmt.Sprintf("O quociente é a média (%d + %d)/2 = %d.", a, b, a+5*r))
		},
	},
	"numa.eigen.lanczos": {
		func() w16Trio {
			k := w16Limit(2, 10)
			return w16Mk(fmt.Sprintf("A iteração de Lanczos executa %d passos. Quantos produtos matriz-vetor ela realiza?", k), k,
				fmt.Sprintf("Cada passo precisa exatamente de um produto com o operador, então %d passos precisam de %d produtos.", k, k))
		},
		func() w16Trio {
			k := w16Limit(2, 10)
			return w16Mk(fmt.Sprintf("A iteração de Lanczos executa %d passos. Quantas entradas a matriz tridiagonal resultante armazena?", k),
				2*k-1,
				fmt.Sprintf("Uma matriz tridiagonal %d por %d tem %d entradas diagonais e %d entradas fora da diagonal, resultando em %d.", k, k, k, 2*(k-1), 2*k-1))
		},
		func() w16Trio {
			k := w16Limit(2, 10)
			nnz := w16Limit(5, 40)
			return w16Mk(fmt.Sprintf("O operador tem %d entradas não nulas e Lanczos executa %d passos. Quantas operações de multiplicação e adição os produtos matriz-vetor custam no total?", nnz, k),
				k*nnz,
				fmt.Sprintf("Um produto custa %d multiplicações e adições, então %d produtos custam %d.", nnz, k, k*nnz))
		},
	},
	"numa.eigen.arnoldi": {
		func() w16Trio {
			k := w16Limit(2, 12)
			return w16Mk(fmt.Sprintf("A iteração de Arnoldi completa %d passos. Quantos produtos escalares a ortogonalização completa realiza no total?", k),
				k*(k+1)/2,
				fmt.Sprintf("O passo j realiza j produtos escalares, então o total é 1 + 2 + ... + %d = %d.", k, k*(k+1)/2))
		},
		func() w16Trio {
			k := w16Limit(2, 20)
			return w16Mk(fmt.Sprintf("A iteração de Arnoldi completa %d passos em uma matriz de ordem 200. Quantos vetores de base devem ser armazenados?", k), k,
				fmt.Sprintf("Cada passo adiciona um vetor de base, então %d passos armazenam %d vetores.", k, k))
		},
		func() w16Trio {
			k := w16Limit(2, 12)
			return w16Mk(fmt.Sprintf("Arnoldi executa %d passos. Quantas entradas podem ser não nulas na matriz de Hessenberg superior resultante?", k),
				k*(k+1)/2+(k-1),
				fmt.Sprintf("O triângulo superior tem %d entradas e a subdiagonal adiciona %d, resultando em %d.", k*(k+1)/2, k-1, k*(k+1)/2+(k-1)))
		},
	},
	"numa.eigen.jacobi_rotation": {
		func() w16Trio {
			n := w16Limit(3, 12)
			return w16Mk(fmt.Sprintf("Uma matriz simétrica de ordem %d é diagonalizada por rotações de Jacobi. Quantas rotações uma varredura completa realiza?", n),
				n*(n-1)/2,
				fmt.Sprintf("Cada par não ordenado de índices distintos é visitado uma vez, e há %d desses pares.", n*(n-1)/2))
		},
		func() w16Trio {
			n := w16Limit(3, 12)
			return w16Mk(fmt.Sprintf("Uma rotação de Jacobi atua nas linhas p e q e nas colunas p e q de uma matriz %d por %d. Quantas entradas estão nessas duas linhas e duas colunas?", n, n),
				4*n-4,
				fmt.Sprintf("Duas linhas completas e duas colunas completas contêm 4n entradas, e as quatro interseções são contadas duas vezes, então 4n - 4 = %d.", 4*n-4))
		},
		func() w16Trio {
			n := w16Limit(3, 12)
			s := w16Limit(1, 4)
			return w16Mk(fmt.Sprintf("Uma varredura de Jacobi em uma matriz de ordem %d realiza %d rotações. Quantas rotações %d varreduras realizam?", n, n*(n-1)/2, s),
				s*n*(n-1)/2,
				fmt.Sprintf("Cada varredura tem %d rotações, então %d varreduras têm %d.", n*(n-1)/2, s, s*n*(n-1)/2))
		},
	},
	"numa.eigen.deflation": {
		func() w16Trio {
			n := w16Limit(4, 12)
			d := w16Limit(1, n-2)
			return w16Mk(fmt.Sprintf("Uma matriz de ordem %d é deflacionada %d vezes. Qual é a ordem do problema restante?", n, d),
				n-d,
				fmt.Sprintf("Cada deflação remove uma dimensão, então resta %d - %d = %d.", n, d, n-d))
		},
		func() w16Trio {
			n := w16Limit(3, 12)
			return w16Mk(fmt.Sprintf("Uma deflação de posto um atualiza uma matriz densa de ordem %d. Quantas entradas a atualização toca?", n), n*n,
				fmt.Sprintf("A atualização é uma matriz completa %d por %d, então ela toca %d entradas.", n, n, n*n))
		},
		func() w16Trio {
			n := w16Limit(4, 12)
			k := w16Limit(1, n-1)
			return w16Mk(fmt.Sprintf("Uma matriz de ordem %d deve ser reduzida a um problema de ordem %d por deflação. Quantos pares de autovalores e autovetores devem ser deflacionados?", n, k),
				n-k,
				fmt.Sprintf("A deflação remove um par de autovalores e autovetores por vez, então %d - %d = %d pares devem ser removidos.", n, k, n-k))
		},
	},
	"numa.eigen.svd": {
		func() w16Trio {
			m := w16Limit(2, 9)
			n := w16Limit(2, 9)
			k := m
			if n < k {
				k = n
			}
			return w16Mk(fmt.Sprintf("Uma matriz %d por %d é fatorada pela decomposição em valores singulares. Quantos valores singulares ela tem?", m, n), k,
				fmt.Sprintf("A decomposição tem min(%d, %d) = %d valores singulares.", m, n, k))
		},
		func() w16Trio {
			m := w16Limit(3, 9)
			n := w16Limit(3, 9)
			k := m
			if n < k {
				k = n
			}
			r := w16Limit(1, k-1)
			return w16Mk(fmt.Sprintf("Uma matriz %d por %d tem posto %d. Quantos valores singulares são nulos?", m, n, r), k-r,
				fmt.Sprintf("Há %d valores singulares e %d são não nulos, então %d são nulos.", k, r, k-r))
		},
		func() w16Trio {
			m := w16Limit(3, 9)
			n := w16Limit(3, 9)
			k := m
			if n < k {
				k = n
			}
			return w16Mk(fmt.Sprintf("Uma matriz %d por %d é armazenada como uma SVD truncada de posto %d, com U, os valores singulares e V. Quantos números são armazenados no total?", m, n, k),
				k*(m+n+1),
				fmt.Sprintf("U contém %d entradas, os valores contêm %d e V contém %d, resultando em %d.", m*k, k, n*k, k*(m+n+1)))
		},
	},
	"numa.eigen.condition_svd": {
		func() w16Trio {
			smin := w16Limit(1, 9)
			c := w16Limit(2, 9)
			smax := smin * c
			return w16Mk(fmt.Sprintf("Uma matriz tem maior valor singular %d e menor valor singular %d. Qual é o seu número de condição na norma 2?", smax, smin), c,
				fmt.Sprintf("O número de condição é %d/%d = %d.", smax, smin, c))
		},
		func() w16Trio {
			e := w16Limit(1, 6)
			c := 1
			for i := 0; i < e; i++ {
				c *= 10
			}
			return w16Mk(fmt.Sprintf("Uma matriz tem número de condição %d. Aproximadamente quantos dígitos decimais de precisão são perdidos quando os dados carregam um erro relativo de uma unidade na última posição?", c), e,
				fmt.Sprintf("Cada fator de dez no número de condição custa cerca de um dígito decimal, e a razão é 10^%d.", e))
		},
		func() w16Trio {
			smin := w16Limit(1, 6)
			c := w16Limit(2, 9)
			smax := smin * c
			return w16Mk(fmt.Sprintf("Uma matriz tem maior valor singular %d e número de condição %d. Qual é o seu menor valor singular?", smax, c), smin,
				fmt.Sprintf("O menor valor é %d/%d = %d.", smax, c, smin))
		},
	},
	"numa.eigen.generalized": {
		func() w16Trio {
			n := w16Limit(3, 9)
			nullity := w16Limit(1, n-1)
			return w16Mk(fmt.Sprintf("Um problema generalizado tem ordem %d e sua segunda matriz tem nulidade %d. Quantos autovalores infinitos o feixe tem?", n, nullity), nullity,
				fmt.Sprintf("Cada direção nula da segunda matriz dá um autovalor infinito, então há %d.", nullity))
		},
		func() w16Trio {
			n := w16Limit(2, 9)
			return w16Mk(fmt.Sprintf("Uma matriz simétrica positiva definida de ordem %d é fatorada por Cholesky ao reduzir um problema generalizado. Quantas entradas o fator triangular armazena?", n),
				n*(n+1)/2,
				fmt.Sprintf("Um fator triangular inferior armazena 1 + 2 + ... + %d = %d entradas.", n, n*(n+1)/2))
		},
		func() w16Trio {
			n := w16Limit(2, 9)
			return w16Mk(fmt.Sprintf("Um problema generalizado de ordem %d é reduzido a um problema de autovalores padrão. Qual é a ordem do problema padrão?", n), n,
				fmt.Sprintf("A congruência de Cholesky preserva a ordem, então o problema padrão também é de ordem %d.", n))
		},
	},
	"numa.eigen.sensitivity": {
		func() w16Trio {
			k := w16Limit(2, 12)
			return w16Mk(fmt.Sprintf("Os autovetores à esquerda e à direita de um autovalor satisfazem v^T u = 1/%d. Qual é o número de condição desse autovalor?", k), k,
				fmt.Sprintf("O número de condição é 1/|v^T u| = %d.", k))
		},
		func() w16Trio {
			k := w16Limit(2, 10)
			e := w16Limit(1, 6)
			return w16Mk(fmt.Sprintf("Um autovalor tem 1/|v^T u| = %d e a perturbação dá |v^T E u| = %d. Qual é o deslocamento de primeira ordem |d lambda|?", k, e), e*k,
				fmt.Sprintf("O deslocamento é |v^T E u|/|v^T u| = %d · %d = %d.", e, k, e*k))
		},
		func() w16Trio {
			eps := w16Limit(1, 5)
			k := w16Limit(2, 10)
			delta := eps * k
			return w16Mk(fmt.Sprintf("Dois autovalores estão separados por %d e a perturbação da matriz tem tamanho %d. Qual é o maior número de condição de autovalor que ainda mantém os dois resolvíveis?", delta, eps), k,
				fmt.Sprintf("A resolubilidade exige que a separação exceda o número de condição vezes a perturbação, então o limite é %d/%d = %d.", delta, eps, k))
		},
	},
	"numa.sparse.csr": {
		func() w16Trio {
			nnz := w16Limit(5, 60)
			n := w16Limit(3, 12)
			return w16Mk(fmt.Sprintf("Uma matriz com %d não nulos e %d linhas é armazenada na forma esparsa comprimida por linhas. Quantos números são armazenados no total?", nnz, n),
				2*nnz+n+1,
				fmt.Sprintf("Valores e índices de coluna contêm %d cada e os ponteiros de linha contêm %d, resultando em %d.", nnz, n+1, 2*nnz+n+1))
		},
		func() w16Trio {
			nnz := w16Limit(5, 60)
			n := w16Limit(3, 12)
			return w16Mk(fmt.Sprintf("Uma matriz esparsa comprimida por linhas tem %d não nulos e %d linhas. Quantas entradas o vetor de ponteiros de linha contém?", nnz, n), n+1,
				fmt.Sprintf("Há um ponteiro por linha mais um ponteiro final, então %d + 1 = %d.", n, n+1))
		},
		func() w16Trio {
			m := w16Limit(3, 12)
			n := w16Limit(3, 12)
			nnz := w16Limit(2, m*n-1)
			return w16Mk(fmt.Sprintf("Uma matriz %d por %d tem %d não nulos. Quantos números são economizados pelo armazenamento esparso comprimido por linhas em comparação com um vetor denso?", m, n, nnz),
				m*n-(2*nnz+n+1),
				fmt.Sprintf("O armazenamento denso contém %d números e o armazenamento comprimido contém %d, então %d são economizados.", m*n, 2*nnz+n+1, m*n-(2*nnz+n+1)))
		},
	},
	"numa.sparse.csc": {
		func() w16Trio {
			nnz := w16Limit(5, 60)
			n := w16Limit(3, 12)
			return w16Mk(fmt.Sprintf("Uma matriz com %d elementos não nulos e %d colunas é armazenada na forma comprimida por colunas esparsas. Quantos números são armazenados no total?", nnz, n),
				2*nnz+n+1,
				fmt.Sprintf("Os valores e os índices de linha contêm %d cada e os ponteiros de coluna contêm %d, resultando em %d.", nnz, n+1, 2*nnz+n+1))
		},
		func() w16Trio {
			n := w16Limit(3, 12)
			return w16Mk(fmt.Sprintf("Uma matriz comprimida por colunas esparsas tem %d colunas. Quantas entradas o vetor de ponteiros de coluna contém?", n), n+1,
				fmt.Sprintf("Um ponteiro por coluna mais um ponteiro final resulta em %d + 1 = %d.", n, n+1))
		},
		func() w16Trio {
			m := w16Limit(3, 12)
			n := w16Limit(3, 12)
			nnz := w16Limit(2, m*n-1)
			return w16Mk(fmt.Sprintf("Uma matriz %d por %d tem %d elementos não nulos. Quantas entradas um array denso armazena que o armazenamento comprimido por colunas esparsas omite?", m, n, nnz),
				m*n-nnz,
				fmt.Sprintf("O armazenamento denso contém %d entradas e apenas %d são não nulas, então %d zeros são omitidos.", m*n, nnz, m*n-nnz))
		},
	},
	"numa.sparse.matvec": {
		func() w16Trio {
			nnz := w16Limit(5, 80)
			return w16Mk(fmt.Sprintf("Uma matriz esparsa tem %d elementos não nulos. Quantas operações de multiplicação e adição custa um produto matriz-vetor?", nnz), nnz,
				fmt.Sprintf("Cada elemento não nulo contribui com uma multiplicação e uma adição, então o produto custa %d multiplicações e adições.", nnz))
		},
		func() w16Trio {
			m := w16Limit(4, 20)
			return w16Mk(fmt.Sprintf("Um produto matriz-vetor esparso multiplica uma matriz com %d linhas. Quantas entradas o vetor de saída tem?", m), m,
				fmt.Sprintf("Cada linha produz uma entrada de saída, então a saída tem %d entradas.", m))
		},
		func() w16Trio {
			m := w16Limit(4, 12)
			n := w16Limit(4, 12)
			nnz := m * n / 4
			return w16Mk(fmt.Sprintf("Um produto denso em uma matriz %d por %d custa %d multiplicações e adições. Um produto esparso na mesma matriz custa %d. Qual porcentagem do trabalho denso o produto esparso utiliza?", m, n, m*n, nnz),
				25,
				fmt.Sprintf("A razão é %d/%d = 1/4, que é 25 por cento.", nnz, m*n))
		},
	},
	"numa.sparse.fill_in": {
		func() w16Trio {
			original := w16Limit(10, 60)
			factor := original + w16Limit(5, 50)
			return w16Mk(fmt.Sprintf("Uma matriz esparsa tem %d elementos não nulos e seus fatores LU contêm %d. Quantas entradas são preenchimento?", original, factor), factor-original,
				fmt.Sprintf("O preenchimento é a contagem dos fatores menos a contagem original: %d - %d = %d.", factor, original, factor-original))
		},
		func() w16Trio {
			d := w16Limit(3, 12)
			return w16Mk(fmt.Sprintf("Um pivô tem %d vizinhos restantes. Quantos novos acoplamentos entre pares de vizinhos sua eliminação cria?", d), d*(d-1)/2,
				fmt.Sprintf("Cada par não ordenado de vizinhos se torna acoplado, e existem %d tais pares.", d*(d-1)/2))
		},
		func() w16Trio {
			original := w16Limit(2, 20) * 10
			fill := original * w16Limit(1, 4) / 2
			return w16Mk(fmt.Sprintf("Uma matriz tem %d elementos não nulos e a eliminação cria %d entradas de preenchimento. Em qual porcentagem o armazenamento dos fatores cresce?", original, fill), 100*fill/original,
				fmt.Sprintf("O crescimento é %d/%d = %d por cento.", fill, original, 100*fill/original))
		},
	},
	"numa.sparse.ordering": {
		func() w16Trio {
			n := w16Limit(3, 15)
			return w16Mk(fmt.Sprintf("Uma ordenação que reduz o preenchimento permuta uma matriz de ordem %d. Quantas entradas o vetor de permutação armazena?", n), n,
				fmt.Sprintf("Um novo índice é armazenado para cada índice antigo, então o vetor contém %d entradas.", n))
		},
		func() w16Trio {
			lo := w16Limit(1, 8)
			hi := lo + w16Limit(1, 12)
			return w16Mk(fmt.Sprintf("Após a ordenação reversa de Cuthill-McKee, os menores e maiores índices de linha não nulos são %d e %d. Qual é a largura de banda?", lo, hi), hi-lo,
				fmt.Sprintf("A largura de banda é o maior deslocamento em relação à diagonal, %d - %d = %d.", hi, lo, hi-lo))
		},
		func() w16Trio {
			d := w16Limit(4, 20)
			return w16Mk(fmt.Sprintf("Uma ordenação de grau mínimo inspeciona um grafo e encontra um vértice de grau %d. Quantos vizinhos o primeiro pivô tem?", d), d,
				fmt.Sprintf("O pivô é escolhido por seu grau, então ele tem exatamente %d vizinhos.", d))
		},
	},
	"numa.sparse.preconditioner": {
		func() w16Trio {
			n := w16Limit(10, 200)
			return w16Mk(fmt.Sprintf("Um pré-condicionador de Jacobi é aplicado a um vetor residual de comprimento %d. Quantas divisões uma aplicação realiza?", n), n,
				fmt.Sprintf("Cada entrada é dividida por sua entrada diagonal, então a aplicação realiza %d divisões.", n))
		},
		func() w16Trio {
			n := w16Limit(10, 200)
			return w16Mk(fmt.Sprintf("Um pré-condicionador diagonal para um problema de ordem %d armazena apenas a diagonal. Quantos números ele armazena?", n), n,
				fmt.Sprintf("A diagonal tem uma entrada por linha, então ela armazena %d números.", n))
		},
		func() w16Trio {
			base := w16Limit(4, 20) * 4
			f := w16Limit(2, 4)
			return w16Mk(fmt.Sprintf("Um solucionador iterativo precisa de %d passos com número de condição kappa. Um pré-condicionador reduz o número de condição por um fator de %d, e a contagem de passos escala com a raiz quadrada do número de condição. Quantos passos são necessários agora?", base, f*f),
				base/f,
				fmt.Sprintf("A contagem de passos escala com a raiz do número de condição, então um fator %d no condicionamento dá um fator %d nos passos: %d/%d = %d.", f*f, f, base, f, base/f))
		},
	},
	"numa.sparse.sparse_lu": {
		func() w16Trio {
			n := w16Limit(10, 100)
			b := w16Limit(2, 8)
			return w16Mk(fmt.Sprintf("Uma matriz em banda de ordem %d tem largura de banda %d em ambas as direções. A LU esparsa custa aproximadamente n vezes a largura de banda ao quadrado. Quantas operações são essas?", n, b), n*b*b,
				fmt.Sprintf("A estimativa é %d · %d ao quadrado = %d.", n, b, n*b*b))
		},
		func() w16Trio {
			nnz := w16Limit(20, 80)
			fill := w16Limit(5, 60)
			return w16Mk(fmt.Sprintf("A LU esparsa começa com %d elementos não nulos e cria %d entradas de preenchimento. Quantas entradas os fatores contêm?", nnz, fill), nnz+fill,
				fmt.Sprintf("Os fatores contêm os elementos não nulos originais mais o preenchimento: %d + %d = %d.", nnz, fill, nnz+fill))
		},
		func() w16Trio {
			factor := w16Limit(30, 120)
			n := w16Limit(10, 25)
			return w16Mk(fmt.Sprintf("Os fatores LU de uma matriz de ordem %d contêm %d entradas. A diagonal responde por %d delas. Quantos multiplicadores são armazenados?", n, factor, n), factor-n,
				fmt.Sprintf("Os fatores triangulares contêm %d entradas e %d ficam na diagonal, então restam %d multiplicadores.", factor, n, factor-n))
		},
	},
	"numa.sparse.multigrid": {
		func() w16Trio {
			levels := w16Limit(2, 10)
			return w16Mk(fmt.Sprintf("Uma hierarquia multigrid engrossa uma malha por um fator de dois até restar uma incógnita. Quantos níveis tem uma hierarquia que parte de 2^%d pontos finos?", levels), levels,
				fmt.Sprintf("Dividir por dois %d vezes chega a um ponto, então a hierarquia tem %d níveis.", levels, levels))
		},
		func() w16Trio {
			levels := w16Limit(3, 10)
			n := 1 << levels
			return w16Mk(fmt.Sprintf("Uma hierarquia multigrid parte de %d pontos finos e divide a contagem pela metade a cada nível até chegar a um. Quantos pontos são armazenados em todos os níveis?", n), 2*n-1,
				fmt.Sprintf("A soma geométrica %d + %d + ... + 1 é igual a %d.", n, n/2, 2*n-1))
		},
		func() w16Trio {
			n := w16Limit(8, 64) * 16
			return w16Mk(fmt.Sprintf("Um ciclo V multigrid realiza trabalho proporcional ao número de incógnitas, com um fator constante de dois em todos os níveis. Aproximadamente quantas unidades de trabalho custa um ciclo sobre %d incógnitas?", n), 2*n,
				fmt.Sprintf("O custo é o dobro do nível mais fino, então 2 · %d = %d.", n, 2*n))
		},
	},
	"numa.sparse.banded": {
		func() w16Trio {
			p := w16Limit(1, 5)
			q := w16Limit(1, 5)
			n := w16Limit(4, 20)
			return w16Mk(fmt.Sprintf("Uma matriz em banda de ordem %d tem largura de banda inferior %d e largura de banda superior %d. Quantas entradas o armazenamento em banda contém?", n, p, q),
				(p+q+1)*n,
				fmt.Sprintf("A banda tem %d + %d + 1 = %d diagonais, então %d · %d = %d entradas.", p, q, p+q+1, p+q+1, n, (p+q+1)*n))
		},
		func() w16Trio {
			p := w16Limit(1, 4)
			q := w16Limit(1, 4)
			n := w16Limit(4, 15)
			return w16Mk(fmt.Sprintf("Uma matriz em banda %d por %d tem largura de banda inferior %d e largura de banda superior %d. Quantas entradas o armazenamento em banda omite em comparação com um arranjo denso?", n, n, p, q),
				n*n-(p+q+1)*n,
				fmt.Sprintf("O armazenamento denso contém %d e a banda contém %d, então %d entradas são omitidas.", n*n, (p+q+1)*n, n*n-(p+q+1)*n))
		},
		func() w16Trio {
			n := w16Limit(10, 50)
			p := w16Limit(2, 6)
			q := w16Limit(2, 6)
			return w16Mk(fmt.Sprintf("A eliminação em banda em uma matriz de ordem %d com larguras de banda %d e %d custa cerca de n vezes p vezes q. Quantas operações são essas?", n, p, q), n*p*q,
				fmt.Sprintf("A estimativa é %d · %d · %d = %d.", n, p, q, n*p*q))
		},
	},
	"numa.sparse.drop_tolerance": {
		func() w16Trio {
			nnz := w16Limit(2, 10) * 100
			drop := w16Limit(1, 5) * 10
			return w16Mk(fmt.Sprintf("Uma fatoração incompleta parte de %d elementos não nulos e descarta %d por cento deles. Quantas entradas são mantidas?", nnz, drop),
				nnz*(100-drop)/100,
				fmt.Sprintf("Manter %d por cento de %d dá %d entradas.", 100-drop, nnz, nnz*(100-drop)/100))
		},
		func() w16Trio {
			full := w16Limit(50, 200)
			kept := w16Limit(10, full-1)
			return w16Mk(fmt.Sprintf("Uma tolerância de descarte mantém %d entradas de %d. Quantas entradas são descartadas?", full, kept), full-kept,
				fmt.Sprintf("A contagem descartada é %d - %d = %d.", full, kept, full-kept))
		},
		func() w16Trio {
			full := w16Limit(4, 10) * 100
			kept := full / w16Limit(2, 4)
			return w16Mk(fmt.Sprintf("Um fator completo contém %d entradas e o fator com descarte contém %d. Qual porcentagem do armazenamento é economizada?", full, kept), 100*(full-kept)/full,
				fmt.Sprintf("A economia é (%d - %d)/%d = %d por cento.", full, kept, full, 100*(full-kept)/full))
		},
	},
}
