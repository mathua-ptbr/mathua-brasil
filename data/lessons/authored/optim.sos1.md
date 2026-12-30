# Restrições SOS1

Um conjunto ordenado especial do tipo um permite que no máximo uma variável de um grupo seja diferente de zero. Ele expressa uma escolha entre alternativas sem introduzir uma variável binária para cada alternativa.

## O conjunto

O solver impõe que no máximo um membro do conjunto ordenado seja diferente de zero. As variáveis são ordenadas, de modo que uma regra de ramificação pode dividir o conjunto por posição em vez de por valor.

## Contra o big-M

Uma ramificação SOS1 costuma ser mais forte do que um interruptor binário, porque a decisão de ramificação usa a ordem. O modelo também evita uma constante grande, o que elimina uma fonte de fragilidade numérica.

## O ajuste à modelagem

Funções lineares por partes e escolhas disjuntivas são os usos naturais. Uma função definida por partes é escrita como combinação convexa dos pontos de quebra com um conjunto SOS1 sobre os segmentos, o que mantém o modelo convexo.

Para verificar seu entendimento, permita um valor diferente de zero, compare a força dos limitantes e escreva uma função definida por partes.

Um conjunto SOS1 é um recurso de modelagem para escolha exclusiva, e sua vantagem sobre o big-M é uma regra de ramificação que usa a ordem.
