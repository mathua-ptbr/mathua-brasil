# Limites para a variância do gradiente

Um limite de variância é o número que determina o tamanho do passo e a taxa de convergência de um método estocástico. Ele pode vir de gradientes limitados ou de desvio limitado em um ótimo.

## Segundo momento limitado

Se a norma quadrada esperada do gradiente é limitada por uma constante, um passo constante converge para uma vizinhança cujo raio escala com o passo e com o limite. Um passo decrescente elimina a vizinhança ao custo de uma taxa mais lenta.

## Variância limitada no ótimo

Uma hipótese mais forte limita a variância na solução em vez de em todos os pontos. A vizinhança então encolhe com o passo da mesma forma, mas a constante é a variância no ótimo, que costuma ser bem menor.

## O termo de relaxação

Algumas análises usam um limite relaxado que cresce com a norma do gradiente. Ele permite ruído ilimitado longe da solução e ainda produz uma vizinhança cujo tamanho depende do ruído no ótimo.

Para verificar sua compreensão, limite a norma quadrada, limite na solução e cresça com a norma.

Escolher entre esses limites não é cosmético. O tamanho do passo, a taxa esperada e a precisão alcançável decorrem todos do limite que a análise assume.
