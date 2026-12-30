# Aproximantes de Padé

Um aproximante de Padé ajusta uma função e suas derivadas em um ponto usando uma razão de polinômios. Ele frequentemente aproxima melhor do que uma série de Taylor truncada.

## Ajustando a série de Taylor

Um aproximante de Padé \([m/n]\) ajusta a série de Taylor até o grau \(m+n\). O numerador tem grau \(m\) e o denominador tem grau \(n\).

Os coeficientes livres somam \(m+n+1\) após a normalização. As condições de ajuste os determinam.

Normalizar a constante do denominador para 1 remove um grau de liberdade redundante.

## O aproximante 1/1 da exponencial

Para \(e^x\), o aproximante \([1/1]\) é \((1+x/2)/(1-x/2)\). Ele ajusta a série até o termo \(x^2\).

Diferentemente de uma série truncada, ele pode capturar um comportamento do tipo polo e pode permanecer preciso mais longe do ponto de expansão.

O aproximante não é a exponencial. Ele concorda com ela apenas próximo ao ponto de expansão.

## Calculando o valor do aproximante

Substitua o valor de \(x\) no numerador e no denominador. O resultado é um número racional, não um termo polinomial.

O denominador não pode ser zero no ponto de avaliação. Um zero próximo limita o intervalo útil da aproximação.

Funções racionais podem modelar polos que polinômios não conseguem, o que é a principal razão para usar um aproximante de Padé.
