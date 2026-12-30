# Método de Heun

**Método de Heun:** Um passo de Runge-Kutta de segunda ordem. A partir de $(t_0,y_0)$ com passo $h$, forme o preditor de Euler $y^* = y_0 + h f(t_0,y_0)$ e, em seguida, corrija com a média das inclinações nos dois extremos: $y_1 = y_0 + \frac{h}{2}(f(t_0,y_0) + f(t_0+h,y^*))$.

## Prever, depois corrigir

O método de Euler usa apenas a inclinação no início, de modo que ignora como a inclinação varia ao longo do passo. Heun calcula a inclinação novamente no ponto final previsto e faz a média das duas, o que cancela o erro de primeira ordem e deixa um erro de ordem $h^3$ por passo.

## Exemplo resolvido: y' = y

1. Com $y(0)=1$ e $h=0.1$, o preditor é $1 + 0.1(1) = 1.1$.
2. As inclinações são 1 no início e 1.1 no preditor.
3. O corretor é $1 + 0.05(2.1) = 1.105$, próximo de $e^{0.1} \approx 1.10517$.

## Erro e estabilidade

O método de Heun é de segunda ordem: reduzir $h$ pela metade diminui o erro global em cerca de quatro vezes. É explícito e fácil de implementar, mas, como todos os métodos explícitos, tem um limite de estabilidade sobre $h$ para equações rígidas. O RK4 faz a média de quatro inclinações e é de quarta ordem, ao custo de quatro avaliações por passo em vez de duas.
