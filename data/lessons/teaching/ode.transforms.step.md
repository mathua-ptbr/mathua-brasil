# Degraus de Heaviside e Impulsos

**Degrau unitário:** $H(t-a)$ é 0 para $t < a$ e 1 para $t \ge a$. Sua derivada no sentido das distribuições é o delta de Dirac $\delta(t-a)$, um pico em $a$ com integral total 1. Ambos modelam entradas que se ligam ou incidem em um instante definido.

## Chaves e picos

O degrau modela uma tensão ligada, uma força aplicada a partir do instante $a$, ou uma válvula aberta. O delta modela um golpe instantâneo, como uma martelada ou um pulso muito curto. Funções ordinárias não conseguem representar o delta, então a transformada de Laplace o trata como uma distribuição.

## Resolvido: transformadas do degrau e do delta

1. $\mathcal{L}\{H(t-a)\} = e^{-as}/s$, pela regra do deslocamento no tempo.
2. $\mathcal{L}\{\delta(t-a)\} = e^{-as}$, porque o delta amostra o núcleo em $t = a$.
3. O delta em 0 transforma-se em 1, a função constante no domínio $s$.

## Por que as distribuições são necessárias

O delta não é uma função no sentido ordinário: é zero em todos os pontos exceto em um, e ainda assim sua integral é 1. Tratá-lo como limite de pulsos estreitos e altos torna as fórmulas corretas, e a transformada de Laplace converte a convolução com um delta em multiplicação por $e^{-as}$. É por isso que a resposta ao impulso e a função de transferência são o mesmo objeto.
