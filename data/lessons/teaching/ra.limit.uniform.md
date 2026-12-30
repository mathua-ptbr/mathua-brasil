# Continuidade Uniforme

**Continuidade uniforme:** uma função é uniformemente contínua em um conjunto quando uma única distância delta controla a saída para todo par de pontos, de modo que o mesmo delta funciona em todo o conjunto.

## A definição

A continuidade uniforme fortalece a continuidade comum ao tornar a escolha de delta independente do ponto. Para todo épsilon positivo existe um único delta positivo tal que quaisquer dois pontos do conjunto que estejam a uma distância menor que delta entre si têm saídas a uma distância menor que épsilon, onde quer que esses pontos estejam. A continuidade comum permite que delta dependa do ponto, além de épsilon, o que é mais fraco. A distinção importa porque a continuidade uniforme é o que permite que um argumento de limite passe de um controle local para uma afirmação válida em todo o conjunto.

## Contínua, mas não uniformemente

A continuidade comum não implica continuidade uniforme. A função que associa x a um sobre x é contínua no intervalo de zero a um, mas não uniformemente, porque perto de zero o gráfico se torna tão íngreme que o delta necessário encolhe até nada à medida que o ponto se aproxima de zero. A função quadrática é contínua em toda a reta, mas não é uniformemente contínua ali, porque pontos distantes exigem um delta muito menor do que pontos próximos da origem para a mesma tolerância de saída.

## Heine-Cantor e suas aplicações

A continuidade uniforme é recuperada em conjuntos compactos. O teorema de Heine-Cantor afirma que uma função contínua em um intervalo fechado e limitado é uniformemente contínua ali, de modo que a compacidade do domínio corrige a falha dos exemplos. A continuidade uniforme é a hipótese que permite que sequências de funções de uma variável troquem limites com continuidade e integração. É também o que garante que uma sequência de Cauchy de entradas produza uma sequência de Cauchy de saídas.
