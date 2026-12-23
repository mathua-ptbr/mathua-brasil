# Códigos convolucionais

Um código convolucional emite bits de saída a partir de uma janela deslizante dos bits de entrada recentes. O codificador é um registrador de deslocamento, e o decodificador busca em uma treliça o caminho mais provável.

## O registrador de deslocamento

Cada bit de entrada desloca-se para dentro de um registrador. Os bits de saída são combinações lineares do conteúdo do registrador, de modo que o código é linear, mas não alinhado em blocos.

## A treliça

Os estados são os conteúdos do registrador. Cada bit de entrada rotula uma transição, e uma sequência recebida é um caminho através da treliça.

## Decodificação de Viterbi

A programação dinâmica mantém o melhor caminho até cada estado em cada passo de tempo, de modo que o custo da busca cresce linearmente com o comprimento da sequência.

Para verificar sua compreensão, desloque um bit para dentro, rotule os estados pelo registrador e mantenha o melhor caminho por estado.

Os códigos convolucionais espalham a redundância ao longo do tempo, em vez de dentro de um bloco. A decodificação de Viterbi transforma a decodificação de máxima verossimilhança em um problema de caminho mais curto em uma treliça.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a fechar, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
