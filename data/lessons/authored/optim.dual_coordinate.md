# Ascensão coordenada dual

A ascensão coordenada dual atualiza uma variável dual por vez, mantendo as demais fixas. Cada atualização é barata e frequentemente tem forma fechada.

## Uma coordenada por vez

Fixar todos os outros multiplicadores reduz o dual a uma função de uma variável. Maximizar essa função fornece o novo valor.

## A atualização

Com restrições de caixa, a atualização é a projeção de um maximizador irrestrito sobre a caixa. Restringir o maximizador aos limites fornece a resposta.

## Convergência

Uma varredura custa uma passagem pelas coordenadas. O método converge quando a maior variação de coordenada fica abaixo de uma tolerância.

Para verificar seu entendimento, fixe os outros multiplicadores, calcule o valor irrestrito e meça uma varredura.

A ascensão coordenada é a contraparte dual da descida coordenada.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se estabilizar, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
