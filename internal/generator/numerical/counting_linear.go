package numerical

import "github.com/chuma-beep/mathua/internal/generator"

func orthogonalProblem() generator.Problem {
	return countNumaVerdicts("Considere estas afirmações sobre polinômios ortogonais e mínimos quadrados.", []numaVerdict{
		{"polinômios ortogonais são ortogonais em relação a um peso", true, "o produto interno carrega o peso"},
		{"os polinômios de Legendre são ortogonais em [-1,1] com peso 1", true, "a família padrão"},
		{"mínimos quadrados podem usar funções de base ortogonais", true, "a base simplifica o sistema"},
		{"as equações normais tornam-se diagonais para uma base ortogonal", true, "os termos cruzados se anulam"},
		{"Gram-Schmidt constrói funções ortogonais", true, "ele remove as projeções"},
		{"os polinômios de Chebyshev são ortogonais com peso 1/sqrt(1-x^2)", true, "o peso de Chebyshev"},
		{"uma base ortogonal melhora o condicionamento", true, "o sistema fica melhor escalonado"},
		{"a série de Fourier usa funções seno e cosseno ortogonais", true, "o sistema ortogonal clássico"},
		{"polinômios ortogonais são ortogonais apenas nos nós dos dados", false, "a ortogonalidade é uma integral"},
		{"os polinômios de Legendre são ortogonais em [0,1]", false, "o intervalo é [-1,1]"},
		{"as equações normais permanecem densas para uma base ortogonal", false, "eles se tornam diagonais"},
		{"Gram-Schmidt destrói a ortogonalidade", false, "ele a cria"},
		{"o peso de Chebyshev é 1", false, "é 1/sqrt(1-x^2)"},
		{"bases ortogonais pioram o condicionamento", false, "elas o melhoram"},
		{"a série de Fourier usa funções não ortogonais", false, "senos e cossenos são ortogonais"},
		{"polinômios ortogonais não podem ser gerados recursivamente", false, "existem recorrências de três termos"},
	})
}

func extrapolationProblem() generator.Problem {
	return countNumaVerdicts("Considere estas afirmações sobre extrapolação.", []numaVerdict{
		{"a extrapolação de Richardson combina aproximações para cancelar o erro dominante", true, "os termos de erro são combinados"},
		{"a integração de Romberg aplica a extrapolação de Richardson à regra do trapézio", true, "essa é a sua construção"},
		{"a extrapolação assume uma expansão assintótica do erro", true, "o cancelamento precisa da forma"},
		{"a extrapolação pode melhorar a ordem de um método", true, "o termo dominante é removido"},
		{"duas estimativas O(h) podem se combinar em uma estimativa O(h^2)", true, "os termos lineares se cancelam"},
		{"o tableau de extrapolação é triangular", true, "cada coluna melhora a anterior"},
		{"a extrapolação pode amplificar o erro de arredondamento em ordem alta", true, "diferenças de valores próximos"},
		{"os tamanhos de passo costumam ser divididos pela metade entre estimativas", true, "a escolha usual de Richardson"},
		{"a extrapolação cancela todos os termos de erro de uma vez", false, "apenas os termos modelados"},
		{"Romberg usa apenas estimativas de Simpson", false, "ele parte do trapézio"},
		{"a extrapolação não precisa de modelo de erro", false, "a expansão é a suposição"},
		{"a extrapolação diminui a ordem", false, "eleva"},
		{"duas estimativas O(h) dão uma estimativa O(h^3)", false, "elas dão O(h^2)"},
		{"o tableau de extrapolação é quadrado e denso", false, "é triangular"},
		{"a extrapolação reduz o erro de arredondamento em todas as ordens", false, "pode ampliá-lo"},
		{"os tamanhos de passo devem dobrar entre estimativas", false, "dividir pela metade é a escolha usual"},
	})
}

func integrationErrorProblem() generator.Problem {
	return countNumaVerdicts("Considere estas afirmações sobre o erro de quadratura.", []numaVerdict{
		{"o erro do trapézio composto é O(h^2) globalmente", true, "segunda ordem"},
		{"o erro de Simpson composto é O(h^4) globalmente", true, "quarta ordem"},
		{"o erro do ponto médio composto é O(h^2) globalmente", true, "segunda ordem"},
		{"o erro envolve uma derivada do integrando", true, "a forma de Euler-Maclaurin"},
		{"dividir h pela metade reduz o erro do trapézio por cerca de quatro", true, "a escala O(h^2)"},
		{"Simpson exige um número par de subintervalos", true, "pares de intervalos"},
		{"uma cota para a derivada fornece uma cota de erro", true, "a estimativa padrão"},
		{"as regras compostas somam os erros locais", true, "cada painel contribui"},
		{"o erro do trapézio composto é O(h) globalmente", false, "é O(h^2)"},
		{"o erro de Simpson composto é O(h^2) globalmente", false, "é O(h^4)"},
		{"o erro do ponto médio composto é O(h^4) globalmente", false, "é O(h^2)"},
		{"o erro é independente do integrando", false, "as derivadas determinam o tamanho"},
		{"dividir h pela metade dobra o erro do trapézio", false, "reduz a um quarto"},
		{"Simpson exige um número ímpar de subintervalos", false, "exige um número par"},
		{"regras compostas não acumulam erro local", false, "os erros locais se somam"},
		{"o limitante do erro não envolve o comprimento do intervalo", false, "o comprimento o escala"},
	})
}

func rombergProblem() generator.Problem {
	return countNumaVerdicts("Considere estas afirmações sobre a integração de Romberg.", []numaVerdict{
		{"Romberg combina estimativas do trapézio", true, "a primeira coluna é o trapézio"},
		{"Romberg usa extrapolação de Richardson", true, "cada coluna cancela um termo de erro"},
		{"Romberg constrói um tableau triangular", true, "uma linha por refinamento"},
		{"Romberg pode atingir ordem alta com poucas avaliações", true, "o reaproveitamento de pontos ajuda"},
		{"a primeira coluna é a regra do trapézio composta", true, "as estimativas de base"},
		{"dividir o passo pela metade fornece a próxima linha", true, "o refinamento padrão"},
		{"Romberg assume suavidade", true, "a expansão do erro precisa disso"},
		{"o arredondamento pode limitar a ordem alcançável", true, "as diferenças amplificam o ruído"},
		{"Romberg usa apenas estimativas de Simpson", false, "ele parte do trapézio"},
		{"Romberg não precisa de extrapolação", false, "a extrapolação é o método"},
		{"o tableau de Romberg é uma única linha", false, "é triangular"},
		{"Romberg não consegue melhorar a regra do trapézio", false, "isso eleva a ordem"},
		{"a primeira coluna é a quadratura de Gauss", false, "é o trapézio"},
		{"dobrar o passo fornece a próxima linha", false, "o passo é dividido pela metade"},
		{"Romberg funciona para integrandos descontínuos sem penalidade", false, "a suavidade é assumida"},
		{"o arredondamento melhora em ordem mais alta", false, "pode piorar"},
	})
}

func adaptiveProblem() generator.Problem {
	return countNumaVerdicts("Considere estas afirmações sobre quadratura adaptativa.", []numaVerdict{
		{"a quadratura adaptativa refina onde o erro é grande", true, "a estimativa orienta a divisão"},
		{"ela compara duas estimativas em um subintervalo", true, "a diferença estima o erro"},
		{"ela pode economizar trabalho em regiões suaves", true, "esses painéis permanecem grosseiros"},
		{"ela usa uma tolerância para decidir a subdivisão", true, "o teste local é baseado em tolerância"},
		{"a recursão divide intervalos", true, "a implementação usual"},
		{"métodos adaptativos lidam com características localizadas", true, "eles concentram esforço"},
		{"o erro total é controlado por testes locais", true, "as cotas locais se somam"},
		{"ela pode ser mais eficiente que uma regra uniforme", true, "menos avaliações desperdiçadas"},
		{"a quadratura adaptativa refina uniformemente", false, "essa é a regra não adaptativa"},
		{"ela ignora estimativas de erro local", false, "elas orientam o refinamento"},
		{"ela sempre usa mais trabalho que uma regra uniforme", false, "ela frequentemente usa menos"},
		{"ela não precisa de tolerância", false, "a tolerância é a regra de parada"},
		{"ela não pode subdividir intervalos", false, "a subdivisão é o método"},
		{"ela falha em características localizadas", false, "essa é a sua força"},
		{"testes locais garantem o erro global exatamente", false, "eles o estimam"},
		{"ela é restrita a polinômios", false, "ela se aplica a integrandos gerais"},
	})
}

func improperProblem() generator.Problem {
	return countNumaVerdicts("Considere estas afirmações sobre integrais impróprias.", []numaVerdict{
		{"uma integral imprópria pode ter limite infinito", true, "um ou ambos os extremos são infinitos"},
		{"pode ter uma singularidade no integrando", true, "o integrando pode explodir"},
		{"a convergência é definida por um limite", true, "o limite de integrais próprias"},
		{"a substituição pode mapear um intervalo infinito em um finito", true, "uma transformação padrão"},
		{"o teste-p dá convergência para p>1 em [1,inf)", true, "a cauda é integrável"},
		{"o teste-p dá convergência para p<1 em (0,1]", true, "a singularidade é integrável"},
		{"frequentemente é necessário dividir em uma singularidade", true, "cada lado é tratado separadamente"},
		{"a quadratura numérica precisa de uma integral finita transformada", true, "as regras padrão assumem painéis finitos"},
		{"integrais impróprias sempre convergem", false, "muitas divergem"},
		{"um limite infinito faz a integral divergir automaticamente", false, "o decaimento pode fazê-la convergir"},
		{"a convergência é decidida pelo integrando em um único ponto", false, "toda a cauda importa"},
		{"a substituição não pode remover um intervalo infinito", false, "frequentemente o mapeia para um finito"},
		{"o teste-p dá convergência para p<1 em [1,inf)", false, "isso diverge"},
		{"o teste-p dá convergência para p>1 em (0,1]", false, "isso diverge"},
		{"uma singularidade nunca precisa ser dividida", false, "a divisão é comum"},
		{"a quadratura padrão lida com limites infinitos diretamente, sem transformação", false, "é necessária uma transformação ou truncamento"},
	})
}

func pivotingProblem() generator.Problem {
	return countNumaVerdicts("Considere estas afirmações sobre pivoteamento na eliminação de Gauss.", []numaVerdict{
		{"o pivoteamento parcial escolhe o maior pivô na coluna", true, "a linha de maior magnitude"},
		{"o pivoteamento reduz o crescimento do erro de arredondamento", true, "evita divisores pequenos"},
		{"um pivô zero exige uma troca de linhas", true, "a eliminação não pode prosseguir"},
		{"o pivoteamento completo busca linhas e colunas", true, "a maior entrada no bloco restante"},
		{"o pivoteamento muda a ordem das equações, não a solução", true, "o sistema é equivalente"},
		{"o pivoteamento escalonado compara as linhas em relação ao seu tamanho", true, "ele normaliza pela escala da linha"},
		{"o pivoteamento melhora a estabilidade", true, "os tamanhos dos multiplicadores permanecem limitados"},
		{"um pivô muito pequeno pode amplificar o erro", true, "a divisão por ele amplifica o arredondamento"},
		{"o pivoteamento parcial escolhe o menor pivô", false, "ele escolhe o maior"},
		{"o pivoteamento aumenta o erro de arredondamento", false, "ele o controla"},
		{"um pivô zero é ignorado", false, "ele deve ser trocado"},
		{"o pivoteamento completo busca apenas linhas", false, "linhas e colunas"},
		{"o pivoteamento muda a solução", false, "a solução permanece inalterada"},
		{"o pivoteamento escalonado ignora o tamanho da linha", false, "o tamanho da linha é a escala"},
		{"o pivoteamento piora a estabilidade", false, "ele a melhora"},
		{"um pivô muito pequeno é inofensivo", false, "ele amplifica o erro"},
	})
}

func gaussSeidelProblem() generator.Problem {
	return countNumaVerdicts("Considere estas afirmações sobre o método de Gauss-Seidel.", []numaVerdict{
		{"Gauss-Seidel atualiza cada componente usando os valores mais recentes", true, "as atualizações são usadas imediatamente"},
		{"é um método iterativo para sistemas lineares", true, "ele refina um palpite inicial"},
		{"ele converge para matrizes diagonalmente dominantes", true, "uma condição suficiente padrão"},
		{"muitas vezes converge mais rápido que Jacobi", true, "os valores mais recentes ajudam"},
		{"a matriz de iteração usa o triângulo inferior", true, "a varredura é para frente"},
		{"um bom chute inicial pode reduzir as iterações", true, "o ponto de partida importa"},
		{"pode divergir para algumas matrizes", true, "a dominância diagonal é suficiente, não necessária"},
		{"é uma iteração estacionária", true, "a matriz de iteração é fixa"},
		{"Gauss-Seidel atualiza usando apenas valores antigos", false, "isso é Jacobi"},
		{"é um método direto", false, "é iterativo"},
		{"sempre converge", false, "pode divergir"},
		{"é sempre mais lento que Jacobi", false, "muitas vezes é mais rápido"},
		{"a matriz de iteração usa apenas o triângulo superior", false, "o triângulo inferior"},
		{"o chute inicial não afeta as iterações", false, "afeta o caminho"},
		{"não pode divergir", false, "pode"},
		{"é um método de Krylov não estacionário", false, "é estacionário"},
	})
}

func leastSquaresQRProblem() generator.Problem {
	return countNumaVerdicts("Considere estas afirmações sobre mínimos quadrados via QR.", []numaVerdict{
		{"QR resolve mínimos quadrados sem formar as equações normais", true, "fatora a matriz de planejamento"},
		{"Q tem colunas ortonormais", true, "a propriedade que a define"},
		{"R é triangular superior", true, "o fator triangular"},
		{"a solução de mínimos quadrados via QR resolve R x = Q^T b", true, "o sistema reduzido"},
		{"QR é mais estável que as equações normais", true, "evita elevar ao quadrado o número de condição"},
		{"Reflexões de Householder produzem QR", true, "uma construção padrão"},
		{"Rotações de Givens produzem QR", true, "outra construção padrão"},
		{"as equações normais elevam ao quadrado o número de condição", true, "essa é a sua fraqueza"},
		{"QR forma as equações normais explicitamente", false, "evita-as"},
		{"Q tem apenas linhas ortogonais", false, "suas colunas são ortonormais"},
		{"R é triangular inferior", false, "é triangular superior"},
		{"a solução resolve Q x = R b", false, "resolve R x = Q^T b"},
		{"QR é menos estável que as equações normais", false, "é mais estável"},
		{"Reflexões de Householder produzem LU", false, "produzem QR"},
		{"Rotações de Givens produzem Cholesky", false, "produzem QR"},
		{"as equações normais melhoram o número de condição", false, "elevam-no ao quadrado"},
	})
}
