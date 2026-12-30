# Precisão

## Das previsões positivas

A precisão é a fração dos casos que o modelo classificou como positivos e que realmente são positivos:

\[
\frac{\text{verdadeiros positivos}}{\text{verdadeiros positivos} + \text{falsos positivos}}.
\]

Com 60 verdadeiros positivos e 20 falsos positivos, é 60 sobre 80, o que dá 75 por cento.

## O custo que ela mede

A precisão responde o quanto uma previsão positiva pode ser confiável. É a métrica a relatar quando um falso positivo é caro: um filtro de spam que descarta e-mails reais, um alerta de fraude que bloqueia uma conta legítima, um teste médico que leva a um procedimento desnecessário.

Um modelo pode aumentar a precisão prevendo positivo apenas quando tem muita certeza, o que é exatamente o que reduz a revocação.

## Trocando com a revocação

Precisão e revocação se movem em direções opostas conforme o limiar de decisão se desloca, e a escolha entre elas é uma afirmação sobre qual erro custa mais, e não uma propriedade do modelo.

A troca é resumida pelo escore F1, a média harmônica das duas, que é alta apenas quando ambas são altas. Citar uma sem a outra é a forma mais comum de fazer um resultado de classificação parecer melhor do que realmente é.
