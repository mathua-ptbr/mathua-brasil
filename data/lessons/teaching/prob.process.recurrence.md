# Recorrência e Tempos de Retorno

Esta aula desenvolve a definição, o cálculo principal e a interpretação da ideia.

## Retornando a um estado

Um estado é recorrente quando uma cadeia que começa nele retorna com probabilidade um. Ele é transiente quando a probabilidade de retorno é menor que um. A recorrência é uma propriedade de toda a cadeia, não de um único caminho, por isso é calculada a partir da estrutura de transição.

Para uma cadeia finita irredutível, todo estado é recorrente. Cadeias infinitas podem ter estados transientes mesmo quando todo estado se comunica com todos os outros, como mostra a caminhada aleatória simples sobre os inteiros.

O primeiro tempo de retorno é o número de passos até que a cadeia volte. Sua esperança é finita para um estado recorrente positivo e infinita para um estado recorrente nulo.

## Probabilidades estacionárias e tempos de retorno

Para uma cadeia irredutível recorrente positiva com distribuição estacionária $\pi$, o tempo esperado de retorno ao estado $i$ é

$$m_i=\frac{1}{\pi_i}.$$

Esta é uma média sobre os retornos, não uma garantia sobre o próximo retorno. Um estado com probabilidade estacionária de um quarto é visitado, em média, uma vez a cada quatro passos.

A identidade conecta a fração de tempo de longo prazo passada em um estado com o tempo de espera entre visitas. É a razão pela qual uma distribuição estacionária pode ser estimada contando visitas em uma longa simulação.

## Recorrência na prática

Para decidir a recorrência a partir de uma matriz de transição, observe as probabilidades de retorno e sua soma. Um estado é recorrente exatamente quando o número esperado de visitas é infinito.

Para a caminhada aleatória simples e simétrica sobre os inteiros, a probabilidade de retorno é um, mas o tempo esperado de retorno é infinito. A caminhada retorna eventualmente, porém a espera média é ilimitada. Essa distinção separa a recorrência da recorrência positiva e importa quando um modelo é usado para prever tempos de espera.
