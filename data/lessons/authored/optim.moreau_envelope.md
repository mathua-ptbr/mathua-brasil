# O envelope de Moreau

O envelope de Moreau suaviza uma função minimizando-a mais uma penalidade de distância. A função suavizada compartilha os minimizadores da original.

## O envelope

O envelope em um ponto é o menor valor da função mais a distância quadrática escalonada. Ele é sempre pelo menos tão pequeno quanto a própria função.

## O gradiente

O gradiente do envelope é o deslocamento escalonado do ponto até sua imagem proximal. Essa identidade é o que torna o envelope útil para otimização.

## O efeito de suavização

Um parâmetro de suavização maior produz um envelope mais plano. A função original é recuperada no limite quando o parâmetro tende a zero.

Para verificar seu entendimento, calcule a imagem proximal, subtraia a imagem proximal do ponto e calcule o valor da função original no ponto.

O envelope é convexo sempre que a função original é convexa. Seu gradiente pode não existir para a função original, o que é justamente o propósito da construção.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
