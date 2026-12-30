# Polinômios Ortogonais

**Polinômios ortogonais:** uma sequência de polinômios cujos produtos internos entre si se anulam, o que torna o sistema de mínimos quadrados diagonal e os coeficientes independentes.

## Por que a ortogonalidade ajuda

Se as funções de base são ortogonais, todo produto interno fora da diagonal nas equações normais é zero, de modo que a matriz é diagonal e cada coeficiente pode ser calculado isoladamente. Construir o ajuste passa então a ser uma lista de quocientes independentes, em vez de um sistema acoplado. O produto interno é uma integral com um peso para dados contínuos e um somatório para dados discretos.

## Resolvido: um coeficiente

Com uma base ortogonal, o coeficiente de cada função de base é o produto interno dos dados com essa função dividido pela norma ao quadrado da função. Não há acoplamento com os outros coeficientes, então cada um pode ser encontrado imediatamente. É a mesma fórmula da projeção de um vetor sobre uma base ortogonal.

## As famílias clássicas

Os polinômios de Legendre são ortogonais em relação ao peso constante no intervalo de menos um a um, e os polinômios de Chebyshev em relação ao peso do inverso da raiz quadrada. Usar as potências simples de x em vez disso é uma escolha ruim, porque elas são altamente correlacionadas e as equações normais tornam-se mal condicionadas. As famílias ortogonais são as bases estáveis para o ajuste polinomial.
