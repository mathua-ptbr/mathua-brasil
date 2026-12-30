# Aprendizado federado

O aprendizado federado treina um modelo compartilhado entre clientes que mantêm seus dados locais. Os clientes calculam atualizações, e um servidor as agrega.

## A rodada

Cada rodada seleciona um subconjunto de clientes, envia o modelo e coleta atualizações. O número de rodadas define o custo de comunicação.

## A média

O servidor calcula a média das atualizações dos clientes, frequentemente ponderada pela contagem de amostras. Uma média ponderada se reduz ao gradiente agrupado quando os clientes são honestos.

## A heterogeneidade

As distribuições dos clientes diferem, então seus gradientes apontam em direções diferentes. Essa discordância retarda a convergência em relação a dados independentes e identicamente distribuídos.

Para verificar seu entendimento, selecione clientes, pondere pelas amostras e meça a discordância.

O aprendizado federado move a computação até os dados em vez de mover os dados até o modelo.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se resolver, refaça-a com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
