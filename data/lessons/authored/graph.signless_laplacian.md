# O laplaciano sem sinal

O laplaciano sem sinal soma a adjacência à matriz de graus, e seu menor autovalor detecta a bipartição.

## A definição

O laplaciano sem sinal é \(Q=D+A\). Ele é positivo semidefinido, e suas somas de linha são os graus, de modo que o vetor de todos os uns é um autovetor com autovalor zero apenas quando o grafo não tem arestas.

## O espectro

Os autovalores são não negativos e somam \(2m\), o grau total. O menor autovalor é zero exatamente quando o grafo tem uma componente bipartida.

## Comparação

O laplaciano é \(D-A\) e o laplaciano sem sinal é \(D+A\). Para um grafo bipartido os dois espectros coincidem após uma mudança de sinal diagonal, e é por isso que a bipartição é visível no menor autovalor sem sinal.

Para verificar sua compreensão, some a adjacência, some os autovalores e escreva ambos os laplacianos.

Mudar o sinal da adjacência muda quais estruturas o menor autovalor detecta.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
