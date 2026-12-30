# Redução de variância

Métodos com variância reduzida mantêm um gradiente de referência (snapshot) e o corrigem com um gradiente barato por amostra. A correção remove a maior parte do ruído.

## O estimador

O gradiente corrigido é a referência mais a diferença entre os gradientes por amostra atual e da referência. Sua esperança é o gradiente completo no ponto atual.

## O custo

Uma passagem cara de referência é amortizada ao longo de muitos passos baratos. A variância cai à medida que a referência envelhece.

## Uma forma simples

Um método comum recalcula a referência a cada época. O passo pode então ser constante, o que elimina a exigência de passo decrescente.

Para verificar seu entendimento, forme o gradiente corrigido, amortize uma referência e use um passo constante.

A redução de variância faz métodos estocásticos de passo constante se comportarem como a descida pelo gradiente completo perto da solução.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se resolver, refaça-a com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
