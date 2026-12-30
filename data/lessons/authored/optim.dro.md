# Otimização robusta em relação à distribuição

A otimização robusta em relação à distribuição minimiza a perda esperada contra um conjunto de distribuições em torno de uma distribuição empírica. O adversário escolhe uma distribuição em vez de um ponto, o que captura a ambiguidade na amostra.

## O conjunto de ambiguidade

O conjunto é definido por uma divergência, uma condição de momento ou uma bola de Wasserstein em torno da medida empírica. Seu raio controla o quanto o adversário pode deslocar massa de probabilidade.

## A forma dual

Para uma bola de divergência, a maximização interna tem uma dual fechada, e o risco no pior caso se torna um risco empírico regularizado. O regularizador penaliza perdas grandes em vez de parâmetros grandes.

## A interpretação

O método fica entre a minimização do risco empírico e a otimização robusta: é menos pessimista do que um modelo de pior caso pontual e mais conservador do que a média amostral.

Para verificar sua compreensão, escolha uma bola de divergência, derive a dual fechada e posicione-a entre a minimização do risco empírico e a abordagem robusta.

Um objetivo robusto em relação à distribuição é o risco empírico com uma reponderação adversarial, e o raio de ambiguidade é o botão entre a média e o pior caso.
