# Coloração total

A coloração total colore vértices e arestas em conjunto, de modo que quaisquer dois elementos incidentes ou adjacentes tenham cores diferentes.

## A definição

Uma coloração total atribui cores a \(V\cup E\). Dois vértices ligados por uma aresta, duas arestas que compartilham um vértice e um vértice com uma aresta incidente devem todos receber cores diferentes.

## A cota inferior

Em um vértice de grau máximo \(\Delta\), o vértice e suas \(\Delta\) arestas incidentes formam uma clique de tamanho \(\Delta+1\) no grafo de conflitos. Portanto, o número cromático total é pelo menos \(\Delta+1\).

## Valores

O grafo completo \(K_n\) tem número cromático total \(n\) para \(n\) ímpar e \(n+1\) para \(n\ge 4\) par. Um caminho com pelo menos três vértices precisa de três cores, e um ciclo precisa de três ou quatro conforme seu comprimento.

Para verificar sua compreensão, colore vértices e arestas, construa a clique de conflitos e colore um grafo completo.

Vértices e arestas competem por cores, e o grau máximo estabelece o piso.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância não se resolver, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
