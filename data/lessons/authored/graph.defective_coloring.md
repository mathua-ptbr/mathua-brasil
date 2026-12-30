# Coloração defeituosa

A coloração defeituosa permite um número limitado de vizinhos da mesma cor em vez de proibi-los.

## A definição

Uma coloração \((k,d)\) usa \(k\) cores e dá a cada vértice no máximo \(d\) vizinhos de sua própria cor. A coloração comum é o caso \(d=0\).

## O limite de grau

Um grafo de grau máximo \(\Delta\) sempre tem uma coloração \((k,d)\) quando \(k(d+1)\ge\Delta+1\). Colorir de forma gulosa em ordem decrescente de grau mantém no máximo \(d\) vizinhos da mesma cor.

## Contagem de arestas

Em uma coloração \((k,d)\), cada classe de cor induz um grafo de grau máximo \(d\), logo tem no máximo \(nd/2\) arestas. Somando sobre as classes, obtém-se um limite para o total de arestas que podem permanecer dentro das classes de cor.

Para verificar seu entendimento, permita \(d\) vizinhos da mesma cor, ordene por grau e limite uma classe de cor.

Tolerar algumas arestas monocromáticas proporciona uma grande redução no número de cores.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
