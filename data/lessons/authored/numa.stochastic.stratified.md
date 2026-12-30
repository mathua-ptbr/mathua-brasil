# Monte Carlo estratificado

A amostragem estratificada divide o domínio em estratos e amostra cada um separadamente. Remover a variação entre estratos do erro é a fonte do ganho.

## O estimador

Cada média de estrato é ponderada por sua probabilidade, e os pesos somam um. O estimador é não viesado quando os estratos particionam o domínio.

## Variância

A variância é a soma ponderada das variâncias dentro dos estratos dividida pelos tamanhos das amostras de cada estrato. A variância entre estratos não entra.

## Alocação

A alocação de Neyman dá mais amostras aos estratos com maior variância vezes tamanho. A alocação proporcional é mais simples e não precisa de estimativa piloto.

Para verificar seu entendimento, pondere as médias dos estratos, some as variâncias dentro dos estratos e aplique a alocação de Neyman.

A estratificação remove a variação que os estratos já explicam.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
