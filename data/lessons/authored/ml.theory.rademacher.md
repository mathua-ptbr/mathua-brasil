# Complexidade de Rademacher

A complexidade de Rademacher mede quão bem uma classe se correlaciona com sinais aleatórios em uma amostra. Ela fornece um limite de generalização dependente dos dados.

## A definição

Faça a média da maior correlação entre a classe e vetores de sinais aleatórios. A esperança é tomada tanto sobre a amostra quanto sobre os sinais.

## O limite

O erro de generalização é, no máximo, o erro empírico mais duas vezes a complexidade mais um termo de confiança. O termo de confiança diminui como \(1/\sqrt{n}\).

## Os vetores de sinais

Com \(n\) pontos, há \(2^n\) vetores de sinais. A estimativa empírica os amostra em vez de enumerá-los.

Para verificar sua compreensão, desenhe os sinais, some a complexidade e conte os vetores.

A complexidade de Rademacher pergunta se a classe consegue ajustar ruído.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com números menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
