# Descida por coordenadas em blocos

A descida por coordenadas em blocos move um grupo de variáveis por vez e mantém o restante fixo. Cada passo resolve um problema menor de forma exata ou aproximada.

## Um bloco por vez

As variáveis são particionadas em blocos. Um passo otimiza um bloco com os demais congelados, o que reduz a dimensão de cada resolução.

## O gradiente do bloco

Com os outros blocos fixos, o gradiente do bloco é a fatia correspondente do gradiente completo. Seu tamanho mede o quão distante o bloco está do seu próprio ótimo.

## Ordem de varredura

Uma varredura cíclica visita cada bloco em ordem e recomeça. Ordens aleatorizadas podem ser mais rápidas quando os blocos estão fortemente acoplados.

Para verificar sua compreensão, fixe os outros blocos, particione as variáveis e conte os blocos por varredura.

A convergência exige que cada subproblema de bloco seja resolvido suficientemente bem. Uma resolução frouxa de um bloco pode travar a varredura.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a se estabilizar, refaça-a com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
