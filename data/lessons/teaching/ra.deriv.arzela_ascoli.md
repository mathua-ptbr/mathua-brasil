# O Teorema de Arzelà-Ascoli

## Equicontinuidade

Uma família de funções é equicontínua quando um único módulo de continuidade serve para todos os membros da família. Para todo épsilon positivo existe um delta positivo tal que entradas dentro de delta produzem saídas dentro de épsilon, uniformemente sobre a família. Isso é mais forte do que a continuidade de cada função individual.

Em um intervalo compacto, a diferenciabilidade com uma cota comum para a derivada implica equicontinuidade pelo teorema do valor médio. Uma constante de Lipschitz comum é outra condição suficiente. A equicontinuidade uniforme é a hipótese central que impede a família de desenvolver oscilações cada vez mais íngremes.

## Limitação uniforme

Uma família é uniformemente limitada quando existe uma única constante que limita o valor absoluto de cada membro em cada ponto. A limitação em um único ponto, junto com a equicontinuidade, já garante a limitação uniforme em um intervalo compacto, porque a equicontinuidade propaga a cota de uma rede finita de pontos para todo o intervalo.

A limitação uniforme sozinha não é suficiente para a compacidade no espaço das funções contínuas. A família de funções x elevado à n-ésima potência no intervalo unitário é uniformemente limitada, mas não é equicontínua, e seu limite é descontínuo. A equicontinuidade é o que descarta esse tipo de degeneração.

## A conclusão de compacidade

O teorema de Arzelà-Ascoli afirma que uma sequência uniformemente limitada e equicontínua de funções contínuas em um intervalo compacto possui uma subsequência uniformemente convergente. O limite é contínuo. Na linguagem dos espaços métricos, a família é relativamente compacta na métrica uniforme.

A demonstração usa um conjunto enumerável e denso de pontos e um argumento diagonal para extrair a convergência nesses pontos, e então a equicontinuidade eleva a convergência pontual à convergência uniforme. O teorema é o análogo, no espaço de funções, do teorema de Bolzano-Weierstrass e é uma ferramenta padrão para provar a existência de soluções de equações diferenciais.
