# A matriz de incidência

A matriz de incidência registra qual vértice encontra qual aresta, e sua matriz de Gram recupera o laplaciano.

## A matriz

Para um grafo com \(n\) vértices e \(m\) arestas, a matriz de incidência \(B\) tem tamanho \(n\times m\). Uma entrada é um quando o vértice é uma extremidade da aresta e zero caso contrário.

## A matriz de Gram

O produto \(BB^{T}\) é igual a \(D+A\), onde \(D\) é a matriz de graus e \(A\) a matriz de adjacência. Essa identidade é a razão pela qual o laplaciano \(D-A\) tem uma versão de incidência com sinais.

## Posto e componentes

Para um grafo conexo, a matriz de incidência tem posto \(n-1\) sobre os reais. Em geral, o posto é \(n-c\), onde \(c\) é o número de componentes conexas, e o espaço nulo registra os indicadores de componente.

Para verificar sua compreensão, dimensione a matriz, multiplique a matriz de incidência e conte as componentes.

A incidência liga arestas a vértices, e multiplicar pela sua transposta reconstrói os dados de grau e adjacência.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, redesenhe-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
