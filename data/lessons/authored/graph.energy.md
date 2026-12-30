# Energia de grafos

A energia de um grafo é a soma dos valores absolutos dos autovalores da matriz de adjacência, uma medida espectral de quão distante o grafo está de ser vazio.

## A definição

A energia de um grafo é \(E(G)=\sum_i|\lambda_i|\), em que o somatório percorre os autovalores da matriz de adjacência. Ela é sempre não negativa e é igual a zero apenas para o grafo vazio.

## Grafos completos

O grafo completo \(K_n\) tem autovalores \(n-1\) e \(-1\) com multiplicidade \(n-1\), de modo que sua energia é \((n-1)+(n-1)=2(n-1)\).

## Grafos bipartidos

Um grafo bipartido tem espectro simétrico, então sua energia é o dobro da soma dos autovalores positivos. O grafo bipartido completo \(K_{m,n}\) tem energia \(2\sqrt{mn}\), o que decorre de seus dois autovalores não nulos \(\pm\sqrt{mn}\).

Para verificar sua compreensão, liste os autovalores, encontre os autovalores e use a simetria espectral.

A energia soma os módulos dos autovalores, portanto mede o tamanho espectral sem levar em conta o sinal.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
