# Otimização com AdaGrad

## Acumulando gradientes ao quadrado

O AdaGrad adapta a taxa de aprendizado a cada parâmetro. Ele acumula os quadrados dos gradientes passados e divide o gradiente atual pela raiz quadrada desse acumulador. No passo t, some o quadrado do gradiente atual ao acumulador: G_t = G_{t-1} + g_t^2. Um primeiro gradiente de 3 dá G_1 = 9. Um segundo gradiente de 4 dá G_2 = 9 + 16 = 25.

## A primeira atualização

A primeira atualização é w_1 = w_0 - eta g_1 / sqrt(G_1). Com g_1 = 3, G_1 = 9 e eta = 10, o denominador é 3 e a atualização é 10. Partindo de w_0 = 20, obtém-se w_1 = 10. O sinal do gradiente controla a direção. Um gradiente positivo diminui o parâmetro.

## Atualizações posteriores e passos decrescentes

No segundo passo, use G_2 no denominador. Com g_2 = 4 e G_2 = 25, a segunda atualização é 10 x 4 / 5 = 8. O segundo passo é menor que o primeiro porque o acumulador cresceu. Esse passo decrescente é o comportamento que define o AdaGrad. Parâmetros com gradientes passados grandes recebem passos menores.
