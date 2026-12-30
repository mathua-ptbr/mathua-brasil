# A perda hinge

A perda hinge penaliza uma margem pequena demais e é zero quando a margem é suficientemente ampla. É a perda por trás da máquina de vetores de suporte.

## A margem

A margem é a distância com sinal de um ponto até a fronteira de decisão. Uma classificação correta com uma margem confortável tem uma margem positiva grande.

## O valor da perda

A perda é a parte positiva de um menos a margem. Uma margem de pelo menos um não custa nada e uma margem abaixo de um custa o déficit.

## O subgradiente

A inclinação é menos um enquanto a margem está abaixo de um e zero acima disso. No ponto anguloso, o subdiferencial é o intervalo entre eles.

Para verificar seu entendimento, tome a distância com sinal, subtraia a margem de um e compare a margem com um.

A região nula é o que torna a solução esparsa nos vetores de suporte. Pontos já bem classificados deixam de puxar a fronteira.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se resolver, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
