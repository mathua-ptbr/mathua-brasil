# Tiro único

O tiro único trata a sequência de controle como a única variável de decisão e simula a dinâmica para obter o estado. A otimização, portanto, vive em um espaço de baixa dimensão, mas enxerga um mapa não linear.

## A parametrização

O controle é discretizado em um número fixo de parâmetros. Para qualquer vetor de parâmetros, a dinâmica é integrada para frente, o que produz toda a trajetória de estados e o custo.

## A sensibilidade

O gradiente do custo em relação aos controles é calculado propagando as derivadas pelo integrador, seja por diferenças finitas, seja por uma passagem adjunta. O adjunto custa uma integração para trás, independentemente do número de controles.

## A fraqueza

Uma pequena mudança em um controle inicial pode deslocar muito um estado tardio, de modo que o problema é mal condicionado e sensível. É por isso que o tiro único tem dificuldade com dinâmicas instáveis e horizontes longos.

Para verificar seu entendimento, discretize o controle, propague as derivadas e amplifique as mudanças iniciais.

O tiro único é simples de enunciar e difícil de condicionar, e o condicionamento é uma propriedade da dinâmica, e não do solucionador.
