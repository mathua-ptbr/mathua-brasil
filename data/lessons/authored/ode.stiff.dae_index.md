# Equações diferenciais algébricas

Uma equação diferencial algébrica carrega restrições algébricas ao lado de equações diferenciais. O índice conta quantas diferenciações transformam a restrição em uma equação diferencial explícita, e ele controla quais integradores se aplicam.

## Forma semi-explícita

As variáveis diferenciais têm suas próprias equações e as variáveis algébricas aparecem apenas por meio de uma restrição. A restrição deve valer em todo instante, então os valores iniciais não podem ser escolhidos livremente.

## O índice

Índice um significa que a restrição pode ser resolvida para a variável algébrica. Índice dois significa que a restrição deve ser diferenciada uma vez antes que isso seja possível, e cada diferenciação extra aumenta o índice em uma unidade.

## Consequências

Valores iniciais consistentes devem satisfazer a restrição e suas derivadas. Métodos BDF e Runge-Kutta implícitos tratam o índice um diretamente, enquanto problemas de índice mais alto precisam de uma redução de índice ou de uma formulação especializada.

Para verificar seu entendimento, separe as variáveis diferenciais e algébricas, tente resolver para a variável algébrica e declare o requisito de consistência.

O índice é o número que decide se um solucionador rígido de uso geral pode ser aplicado sem reescrever o modelo.
