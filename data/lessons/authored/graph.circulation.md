# Circulações

Uma circulação é um fluxo sem fonte e sem sumidouro. Todo vértice conserva o fluxo, e as circulações viáveis formam um cone.

## Conservação

Em todo vértice, a vazão de entrada é igual à vazão de saída. Uma circulação pode transportar fluxo ao longo de um ciclo sem qualquer suprimento externo, e o fluxo nulo é sempre viável.

## Limites inferiores

Com limites inferiores \(l_e\) e limites superiores \(u_e\), uma circulação viável existe exatamente quando todo corte tem capacidade suficiente para absorver os limites inferiores que o atravessam. Subtrair os limites inferiores transforma a questão em um problema comum de viabilidade de fluxo.

## Decomposição em ciclos

Toda circulação se decompõe em fluxos ao longo de ciclos simples. A decomposição não é única, mas o fluxo total em qualquer corte é fixado pela circulação.

Para verificar seu entendimento, equilibre a vazão de entrada e a de saída, subtraia os limites inferiores e encontre um ciclo positivo.

Remova a fonte e o sumidouro, e o que resta é um fluxo que só se move em laços.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
