# O passo do ponto proximal

Um passo proximal troca um pouco de objetivo por um deslocamento mais curto. Ele transforma um passo de gradiente instável em um firmemente contrativo.

## O passo proximal

A atualização minimiza o objetivo mais metade da distância ao quadrado a partir do ponto atual, escalada pelo passo. A penalidade mantém o novo ponto próximo do antigo.

## O ponto fixo

Um ponto é ótimo exatamente quando é igual à sua própria imagem proximal. É por isso que as iterações proximais convergem para minimizadores, e não para pontos estacionários de uma penalidade.

## Escolha do passo

Um passo maior torna o método mais parecido com uma projeção, e um passo menor o torna mais parecido com a descida do gradiente. O fator de contração depende dessa escolha.

Para verificar seu entendimento, adicione a quadrática à penalidade de distância, aplique a aplicação proximal e aplique a aplicação repetidamente.

O passo proximal é implícito, então costuma ser resolvido em forma fechada. Um objetivo quadrático fornece um simples escalonamento do gradiente.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a estabilizar, refaça-a com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
