# Problemas de minimax

Um problema de minimax pede uma escolha que seja boa contra o pior caso. O objetivo é escrito como o mínimo sobre um bloco de variáveis do máximo sobre outro, e os dois blocos puxam em direções opostas.

## O problema externo e o interno

Para cada escolha do primeiro bloco, o problema interno maximiza sobre o segundo. O objetivo externo é esse máximo, e o solucionador o minimiza. O máximo interno geralmente não é suave, então um problema de minimax herda quinas mesmo quando as funções subjacentes são suaves.

## Quando as ordens comutam

Trocar as duas operações não é gratuito em geral. Uma desigualdade de minimax sempre vale em uma direção, e a igualdade exige uma estrutura convexo-côncava, um conjunto compacto e uma condição de continuidade. Sem a igualdade, um ponto de minimax e um ponto de sela são objetos diferentes.

## Por que a formulação aparece

Projeto para o pior caso, regressão robusta e teoria dos jogos produzem todos um adversário interno. Escrever o adversário explicitamente mantém a garantia visível: o valor reportado é atingido contra um pior caso concreto, e não uma média.

Para verificar sua compreensão, fixe o primeiro bloco, enuncie a desigualdade unilateral e modele a incerteza adversarial.

Um problema de minimax é o modelo certo sempre que a incerteza é adversarial, e o máximo interno é o preço da garantia.
