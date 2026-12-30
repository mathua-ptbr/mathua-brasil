# ADMM de consenso

O ADMM de consenso dá a cada bloco uma cópia local da variável compartilhada. As cópias são aproximadas por uma penalidade, e a média é o valor de consenso.

## Cópias locais

Cada bloco mantém sua própria cópia da variável global. Seu objetivo local enxerga apenas sua cópia, de modo que os blocos permanecem independentes.

## A penalidade de consenso

Uma penalidade quadrática mede cada cópia em relação à média global. O peso da penalidade controla quão estritamente as cópias devem concordar.

## A ordem de atualização

Cada bloco atualiza sua cópia, depois a variável global se torna a média, e então as variáveis duais absorvem a discordância. Uma passagem é uma iteração do ADMM.

Para verificar seu entendimento, some as cópias locais, subtraia a média de uma cópia e calcule cada desvio.

A média é o que torna o método distribuído. Nenhum bloco jamais vê os dados de outro bloco, apenas a média compartilhada.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se estabilizar, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
