# Regra de Cramer para duas equações

A regra de Cramer resolve um sistema linear quadrado com determinantes. Para duas equações em duas incógnitas, cada incógnita é uma razão entre dois determinantes: o denominador é o determinante da matriz dos coeficientes, e cada numerador substitui uma coluna pelos termos constantes.

## Determinantes como denominadores

Para o sistema \(ax+by=e\) e \(cx+dy=f\), o determinante dos coeficientes é \(D=ad-bc\). Ele mede o quanto as duas equações discordam quanto à direção. Se \(D\ne0\), as retas se cruzam uma vez e o sistema tem solução única.

O mesmo \(D\) fica no denominador de todas as incógnitas. Calcule-o uma vez, com cuidado, e confira seu sinal. Um erro de sinal em \(D\) altera as duas respostas, e é por isso que o determinante merece uma linha de trabalho só para ele.

## Construindo os dois numeradores

Substitua a coluna do \(x\) pelos termos constantes e mantenha a coluna do \(y\): \(D_x=ed-bf\). Substitua a coluna do \(y\) e mantenha a coluna do \(x\): \(D_y=af-ec\). Então \(x=D_x/D\) e \(y=D_y/D\).

O padrão é a substituição de coluna, não de linha. Misturar as duas produz um número plausível que falha na substituição. Depois de calcular, substitua os dois valores nas equações originais. Uma verificação rápida detecta a maioria dos deslizes aritméticos.

## Sistemas singulares

Se \(D=0\), o denominador se anula e a regra de Cramer não consegue produzir uma resposta única. As retas são paralelas ou coincidentes. Um determinante nulo, portanto, nem sempre significa que não há solução; significa que o sistema precisa de um teste diferente.

Substitua para distinguir os dois casos. Uma contradição como \(0=5\) significa que não há solução. Uma identidade como \(0=0\) significa infinitas soluções. A regra de Cramer é uma ferramenta para o caso de solução única, e reconhecer quando ela não se aplica faz parte de usá-la bem.
