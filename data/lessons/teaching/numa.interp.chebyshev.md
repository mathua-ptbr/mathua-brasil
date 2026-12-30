# Nós de Chebyshev

**Nós de Chebyshev:** um conjunto de nós de interpolação agrupados em direção às extremidades do intervalo que minimiza o maior valor absoluto do produto dos nós, controlando o fenômeno de Runge.

## Agrupamento em direção às extremidades

Nós igualmente espaçados são densos no meio e esparsos nas extremidades, que é exatamente onde o produto dos nós é maior e o interpolante oscila. Os nós de Chebyshev são espaçados por uma regra de cosseno, de modo que se adensam em direção aos extremos e se tornam mais esparsos no meio. Esse adensamento cancela o crescimento do termo da derivada e mantém o erro limitado.

## Resolvido: um erro limitado

Com os nós de Chebyshev, o produto dos nós tem o menor valor absoluto máximo possível entre todos os conjuntos de nós do mesmo tamanho. A propriedade minimax é a definição do polinômio de Chebyshev, e ela faz com que o produto dos nós seja limitado em vez de crescer. O interpolante então converge para qualquer função com um pouco de suavidade.

## Da teoria à prática

Os nós de Chebyshev são usados sempre que a interpolação ou a quadratura precisa ser precisa em um intervalo fixo. O mesmo agrupamento está na base da quadratura de Chebyshev e dos métodos rápidos para aproximar funções suaves. Eles são a resposta padrão à questão de onde colocar os pontos de amostragem.
