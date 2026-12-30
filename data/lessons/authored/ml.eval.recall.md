# Revocação

## Das positivas que existem

A revocação é a fração dos casos positivos reais que o modelo encontrou:

\[
\frac{\text{verdadeiros positivos}}{\text{verdadeiros positivos} + \text{falsos negativos}}.
\]

Com 40 encontrados e 10 perdidos, a revocação é 40 sobre 50, o que dá 80 por cento.

## O custo que ela mede

A revocação responde quantas das coisas que importavam foram capturadas. É a métrica a relatar quando um falso negativo é caro: um teste de triagem que deixa passar um caso, uma verificação de segurança que aprova uma falha, uma busca que não retorna nada relevante.

Um modelo pode aumentar a revocação prevendo positivo com mais frequência, o que é exatamente o que reduz a precisão.

## As duas juntas

Precisão e revocação são duas visões da mesma matriz de confusão, e nenhuma delas sozinha descreve um classificador. Relatar o par, ou o escore F1 que as combina, é o que mantém um resultado comparável entre modelos e honesto quanto ao compromisso assumido.

O limiar que as equilibra é escolhido a partir dos custos dos dois erros, o que é uma decisão sobre a aplicação e não sobre o modelo, e vale a pena declará-lo explicitamente quando um resultado é relatado.
