# Projeção ortogonal

A projeção ortogonal retorna o ponto de um conjunto mais próximo de um ponto dado. Para um conjunto convexo, ela é única e não expansiva.

## A definição

A projeção minimiza a distância até a entrada sobre o conjunto. O resíduo é ortogonal a toda direção viável na projeção.

## Um conjunto convexo

Para um conjunto convexo, a projeção é única. Um conjunto não convexo pode ter vários pontos mais próximos, e a projeção pode saltar conforme a entrada se move.

## Não expansividade

Projeções sobre conjuntos convexos nunca aumentam as distâncias entre pontos. Essa propriedade é o que torna os métodos projetados estáveis.

Para verificar seu entendimento, projete um ponto, projete sobre um conjunto convexo e compare duas projeções.

A projeção é como um passo com restrição se torna viável sem uma resolução com restrição.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a se resolver, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
