# Sistemas de rotação

Um sistema de rotação registra a ordem cíclica das arestas ao redor de cada vértice, e essa ordem determina as faces de um mergulho.

## Dardos

Cada aresta tem dois dardos, um em cada direção. Um grafo com \(m\) arestas tem \(2m\) dardos, e um sistema de rotação ordena os dardos que saem de cada vértice de forma cíclica.

## Faces a partir da rotação

Seguindo a regra de que o próximo dardo é o sucessor do dardo reverso, traçam-se as faces. Para um mergulho planar conexo, a fórmula de Euler dá \(f=m-n+2\) faces.

## Gênero

O sistema de rotação determina a superfície de mergulho por meio de \(n-m+f=2-2g\) para uma superfície orientável de gênero \(g\). Um sistema de rotação planar tem gênero zero, e qualquer outro sistema de rotação revela uma alça.

Para verificar sua compreensão, dobre a contagem de arestas, siga a regra do sucessor e conte vértices, arestas e faces.

Uma ordem cíclica em cada vértice é suficiente para reconstruir as faces e a superfície.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância não se resolver, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
