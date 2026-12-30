# Triangulações de superfícies

Uma triangulação de uma superfície conta vértices, arestas e faces. A característica de Euler restringe as contagens, e a incidência aresta-face fornece uma segunda relação linear.

## Característica de Euler

Para uma superfície triangulada, \(\chi = V - E + F\). A contagem é independente da triangulação, o que a torna um invariante.

## Contagem de arestas

Cada face tem três arestas e cada aresta faz fronteira com duas faces, logo \(3F = 2E\). Combinado com a característica de Euler, uma superfície triangulada fechada satisfaz \(E = 3(V - \chi)\).

## Contagem de faces

As mesmas relações fornecem \(F = 2(V - \chi)\) para uma superfície triangulada fechada. Um toro triangulado com sete vértices tem catorze faces.

Para verificar seu entendimento, some vértices e faces, use três faces por contagem de arestas e dobre o excedente de vértices.

As triangulações transformam a característica de Euler em contabilidade.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância não se resolver, redesenhe-a com valores menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
