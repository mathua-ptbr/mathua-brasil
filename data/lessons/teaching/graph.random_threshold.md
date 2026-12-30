# Limiares em Grafos Aleatórios

**Grafo aleatório G(n,p):** O modelo de Erdős–Rényi $G(n,p)$ tem $n$ vértices rotulados, e cada uma das $\binom{n}{2}$ arestas possíveis está presente de forma independente com probabilidade $p$.

## O modelo G(n,p)

Em $G(n,p)$ o número de arestas é uma variável aleatória binomial com $\binom{n}{2}$ tentativas e probabilidade de sucesso $p$, então em média há $p \binom{n}{2}$ arestas. O grau de um vértice é binomial com $n-1$ tentativas. Uma propriedade é chamada monótona quando adicionar arestas não pode destruí-la, e um limiar é um valor de $p$ em torno do qual a probabilidade da propriedade salta de perto de zero para perto de um para $n$ grande.

## Resolvido: a componente gigante

Em $p = c/n$ o comportamento depende da constante $c$. Quando $c < 1$ toda componente tem tamanho $O(\log n)$, e quando $c > 1$ surge uma componente única de tamanho linear em $n$ que coexiste com componentes pequenas. Essa transição de fase em $c = 1$ é o limiar de Erdős–Rényi para uma componente gigante, e é o resultado inicial mais preciso sobre $G(n,p)$.

## Conexidade e vértices isolados

O limiar para $G(n,p)$ ser conexo é $p = (\log n)/n$, posterior ao limiar da componente gigante. A razão é o último pequeno obstáculo: vértices isolados. Logo abaixo de $(\log n)/n$ o número esperado de vértices isolados ainda é grande, então o grafo é desconexo com alta probabilidade, e logo acima dele o grafo se torna conexo. Muitos limiares são explicados pelo desaparecimento de uma configuração proibida pequena e específica.
