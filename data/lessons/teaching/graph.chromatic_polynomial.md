# O Polinômio Cromático

**Polinômio cromático:** Para um grafo $G$, a função $P(G,k)$ conta as colorações próprias de $G$ com $k$ cores. É um polinômio em $k$, e seu valor em um inteiro positivo é o número de colorações com essa quantidade de cores.

## Contando colorações como um polinômio

Colora os vértices um de cada vez. O número de escolhas em cada passo depende de quantos vizinhos já coloridos o vértice possui, então a contagem é um produto de termos como $k - j$. O resultado é um polinômio, e o número cromático é o menor $k$ positivo para o qual ele é diferente de zero.

## Resolvido: caminhos, ciclos e grafos completos

1. Um caminho com $n$ vértices tem $P(P_n,k) = k(k-1)^{n-1}$: escolha a primeira cor livremente e cada vértice seguinte evita a cor do seu antecessor.
2. Um ciclo tem $P(C_n,k) = (k-1)^n + (-1)^n(k-1)$.
3. O grafo completo tem $P(K_n,k) = k(k-1)\cdots(k-n+1)$, o fatorial decrescente.
4. Uma árvore com $n$ vértices tem o mesmo polinômio que $P_n$.

Por exemplo, $P(P_4,3) = 3 \cdot 2^3 = 24$, e $P(C_4,3) = 2^4 + 2 = 18$.

## Calculando e fatorando

O polinômio cromático satisfaz a deleção-contração: $P(G,k) = P(G-e,k) - P(G/e,k)$ para uma aresta $e$ que não seja laço, onde $G/e$ contrai $e$. Ele também se fatora sobre os blocos do grafo, porque as colorações de blocos separados se combinam de forma independente. Seu grau é o número de vértices e seu coeficiente líder é 1.
