# O laplaciano normalizado

O laplaciano normalizado divide o laplaciano pelos graus, o que torna seu espectro comparável entre grafos de tamanhos diferentes.

## A definição

O laplaciano normalizado é \(\mathcal{L}=I-D^{-1/2}AD^{-1/2}\) para um grafo sem vértices isolados. Suas entradas são um na diagonal, \(-1/\sqrt{d_i d_j}\) ao longo de uma aresta e zero nas demais posições.

## O espectro

Os autovalores estão em \([0,2]\), e o número de autovalores nulos é igual ao número de componentes conexas. O traço é \(n\), o número de vértices.

## Comparação

Para um grafo \(d\)-regular, \(\mathcal{L}=L/d\), então o espectro normalizado é o espectro do laplaciano comum multiplicado por \(d\). O grafo completo \(K_n\) tem autovalores zero e \(n/(n-1)\) com multiplicidade \(n-1\).

Para verificar sua compreensão, inverta os graus em raiz quadrada, limite os autovalores e escale um grafo regular.

Normalizar pelo grau coloca todos os grafos na mesma escala espectral sem alterar a contagem de componentes.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
