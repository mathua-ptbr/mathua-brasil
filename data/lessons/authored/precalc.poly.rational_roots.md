# O teorema das raízes racionais

## De onde vêm os candidatos

Se um polinômio com coeficientes inteiros tem uma raiz racional, então, na forma irredutível, essa raiz tem a forma

\[
\pm\frac{\text{um divisor do termo constante}}{\text{um divisor do coeficiente líder}}.
\]

Tanto o numerador quanto o denominador estão restritos, e é isso que torna a lista finita. Um polinômio cujo coeficiente líder é 1 tem apenas os divisores do seu termo constante para testar.

## Contando os candidatos

O número de candidatos é o número de divisores do termo constante vezes o número de divisores do coeficiente líder, e depois dobrado pelos dois sinais.

Para um coeficiente líder 2 e um termo constante 12, as contagens de divisores são 2 e 6, então há \(2 \times 6 = 12\) candidatos antes de acrescentar os sinais.

## O que ele é e o que não é

O teorema fornece candidatos, não raízes: um candidato pode falhar, e um polinômio sem raiz racional ainda tem uma lista completa de candidatos que todos falham. Ele também não diz nada sobre raízes irracionais ou complexas, então um polinômio cúbico pode ter três raízes reais e nenhuma racional.

O uso prático é reduzir uma busca ilimitada a uma lista curta e, em seguida, testar essa lista por substituição, que é onde o teorema do resto faz o trabalho.
