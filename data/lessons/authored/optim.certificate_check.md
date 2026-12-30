# Verificando um certificado dual

Um certificado dual é uma prova curta de que um ponto proposto é ótimo. Verificá-lo custa uma avaliação de resíduo em vez de uma resolução completa.

## O que um certificado prova

Um ponto dual viável com o mesmo valor do ponto primal prova que ambos são ótimos. O certificado é o ponto dual junto com essa igualdade.

## O teste do resíduo

A estacionariedade é um resíduo que deve se anular e uma condição de viabilidade dual que deve valer. Um resíduo não nulo ou um sinal violado rejeita o certificado.

## Lendo uma falha

Um resíduo pequeno mas não nulo aponta para a linha de estacionariedade que está errada. Um sinal violado aponta para uma restrição cujo multiplicador tem a direção errada.

Para verificar seu entendimento, monte a expressão de estacionariedade, confira cada multiplicador e compare os valores primal e dual.

A verificação é barata porque avalia um candidato em vez de procurá-lo. É o último passo de muitos solvers cônicos.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a se resolver, redesenhe-a com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
