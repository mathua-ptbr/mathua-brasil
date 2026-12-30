# Classificadores Naive Bayes

## Independência condicional

Um classificador Naive Bayes aplica a regra de Bayes ao rótulo de classe e assume que as características são condicionalmente independentes dada a classe. A verossimilhança conjunta de um vetor de características se fatora em um termo por característica.

A suposição raramente é exatamente verdadeira, mas o classificador costuma funcionar bem porque a decisão precisa apenas da maior posterior, e não de uma probabilidade calibrada.

## Estimação e suavização

As probabilidades a priori das classes vêm das frequências observadas das classes. As probabilidades das características vêm das contagens dentro de cada classe, e uma pequena pseudocontagem é adicionada para que um valor não observado não force toda a posterior a zero.

Com a suavização de Laplace, uma contagem de c sucessos em n tentativas sobre k resultados possíveis torna-se c mais um dividido por n mais k. O valor suavizado permanece estritamente entre zero e um.

## Contagem de parâmetros

Um modelo multinomial com k classes, d características e v valores possíveis por característica armazena k vezes d vezes v probabilidades condicionais, além das probabilidades a priori das classes. Um modelo de Bernoulli armazena duas probabilidades por característica por classe, resultando em k vezes a quantidade 2d mais um.

Como a contagem de parâmetros cresce linearmente com o número de características, o Naive Bayes continua barato de treinar mesmo quando a dimensão das características é grande.
