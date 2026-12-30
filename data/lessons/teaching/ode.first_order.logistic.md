# A Equação Logística

A equação logística modela uma população que cresce rapidamente no início e depois desacelera à medida que se aproxima de um limite estabelecido pelo seu ambiente.

## O modelo logístico

A equação é

$$\frac{dP}{dt} = rP\left(1 - \frac{P}{K}\right),$$

onde $P$ é a população, $r > 0$ é a taxa de crescimento intrínseca e $K > 0$ é a capacidade de suporte. Quando $P$ é pequeno, o fator $1 - P/K$ é próximo de 1 e a população cresce quase exponencialmente. À medida que $P$ se aproxima de $K$, o fator se aproxima de 0 e o crescimento desacelera.

## Capacidade de suporte e equilíbrios

Iguale o lado direito a zero. As soluções constantes são $P = 0$ e $P = K$. A solução nula é instável: uma pequena população positiva se afasta dela. A capacidade de suporte $K$ é estável, pois populações abaixo de $K$ aumentam e populações acima de $K$ diminuem.

## Crescimento máximo e comportamento a longo prazo

A taxa de crescimento é uma parábola com concavidade para baixo em função de $P$. Seu máximo ocorre na metade do caminho até a capacidade de suporte, em $P = K/2$. Substituindo, obtém-se uma taxa de crescimento máxima de $rK/4$. Toda solução positiva com $0 < P(0) < K$ aumenta e se aproxima de $K$ quando $t \to \infty$; toda solução acima de $K$ diminui em direção a $K$.
