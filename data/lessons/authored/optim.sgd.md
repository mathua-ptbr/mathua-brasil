# Passos de gradiente estocástico

O gradiente descendente estocástico substitui o gradiente completo por uma estimativa não viesada a partir de uma amostra ou de um pequeno lote. O passo é ruidoso, mas barato.

## A atualização

O novo ponto é o ponto antigo menos o passo vezes o gradiente amostrado. O gradiente amostrado tem o gradiente verdadeiro como sua esperança, de modo que o ruído se cancela ao longo da trajetória.

## Tamanhos do passo

Um passo fixo converge para uma vizinhança cujo raio escala com o passo e com o ruído. Um passo decrescente encolhe esse raio em direção a zero.

## O que é garantido

Com um passo decrescente e variância limitada, a média das iteradas se aproxima de um ponto estacionário. A convexidade reforça a taxa, mas não é necessária para a estacionariedade.

Para verificar sua compreensão, aplique um passo amostrado, avalie um cronograma e declare o alvo de estacionariedade.

A descida estocástica troca passos baratos por ruído, e o cronograma do passo decide quanto ruído permanece.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se estabilizar, refaça-a com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
