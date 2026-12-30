# Somas de Riemann

Uma soma de Riemann transforma uma função contínua em uma soma finita de retângulos. Ela é a ponte entre somar valores e integrar uma função.

## Particionando um intervalo

Uma partição de \([a,b]\) divide o intervalo em subintervalos. Se os subintervalos têm largura igual e há \(n\) deles, a largura é \(\Delta x=(b-a)/n\). Escolha um ponto amostral em cada subintervalo, como o extremo esquerdo, o extremo direito ou o ponto médio.

A escolha do ponto amostral importa para uma soma finita. Para \(f(x)=x^2\) em \([0,3]\) com três subintervalos, os extremos direitos são 1, 2 e 3. A soma de Riemann à direita é \(1^2+2^2+3^2=14\), porque cada retângulo tem largura um.

## Construindo uma soma de Riemann

Para uma partição com larguras \(\Delta x_i\) e pontos amostrais \(x_i^*\), a soma de Riemann é \(\sum f(x_i^*)\Delta x_i\). Uma soma pelos extremos direitos usa o extremo direito de cada subintervalo. Uma soma pelos extremos esquerdos usa o extremo esquerdo.

Em \([0,4]\) com quatro subintervalos unitários, os extremos esquerdos para \(f(x)=x\) são 0, 1, 2 e 3, então a soma à esquerda é 6. Os extremos direitos são 1, 2, 3 e 4, então a soma à direita é 10. As duas somas diferem porque a função é crescente.

## A integral definida como um limite

À medida que o número de subintervalos cresce e a maior largura tende a zero, as somas de Riemann se aproximam da integral definida. Para uma função integrável, \(\lim_{n\to\infty}\sum f(x_i^*)\Delta x=\int_a^b f(x)\,dx\).

O limite é independente dos pontos amostrais para uma função contínua. Para \(f(x)=x\) em \([0,4]\), tanto as somas à esquerda quanto à direita se aproximam da área 8. Esse valor limite é a integral definida, e ela pode ser positiva, negativa ou zero.
