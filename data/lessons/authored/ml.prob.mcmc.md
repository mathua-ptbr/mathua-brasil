# Monte Carlo via cadeias de Markov

O Monte Carlo via cadeias de Markov (MCMC) gera amostras correlacionadas cuja distribuição de longo prazo é a posteriori desejada. Um núcleo de transição deixa a distribuição-alvo invariante, e a cadeia mistura-se em direção a ela.

## A matriz de transição

Uma cadeia com \(n\) estados tem uma matriz de transição \(n \times n\). Cada linha soma um, pois todo estado escolhe um próximo estado.

## Estacionariedade

Uma distribuição é estacionária quando uma transição a deixa inalterada. A distribuição-alvo é estacionária por construção, não por sorte.

## Burn-in e autocorrelação

As primeiras amostras dependem do ponto de partida, por isso são descartadas como burn-in. O tempo de autocorrelação determina quantas amostras são necessárias para um dado tamanho efetivo de amostra.

Para verificar sua compreensão, conte as entradas da matriz, teste a invariância e escolha um burn-in.

Uma cadeia de Markov explora a posteriori, e os diagnósticos decidem se ela já misturou.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas é o método que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com números menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
