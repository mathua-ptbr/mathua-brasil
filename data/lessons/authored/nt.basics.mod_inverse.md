# Inversos modulares

Um inverso modular desfaz a multiplicação módulo n. Ele existe exatamente quando o multiplicador é coprimo ao módulo, e o algoritmo de Euclides estendido o encontra.

## A congruência inversa

O inverso de a módulo n é o menor resíduo x tal que a x é congruente a 1 módulo n. O algoritmo de Euclides estendido escreve 1 como combinação de a e n, e o coeficiente de a é o inverso. Reduza esse coeficiente ao intervalo de 0 a n menos 1.

## Resolvendo uma congruência linear

Para resolver a x congruente a b, multiplique ambos os lados pelo inverso de a. A resposta é o menor resíduo não negativo do produto. A coprimalidade de a e n é o que faz o inverso existir e a solução ser única módulo n.

## Por que a coprimalidade importa

Se a e n compartilham um fator maior que 1, nenhum inverso existe. A congruência ainda pode ter soluções, mas elas não são únicas módulo n. Verificar o MDC antes de inverter evita uma resposta falsa.

As três seções formam uma cadeia. A primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado no contexto. A prática pede uma família de cada seção, de modo que os três movimentos permaneçam conectados.
