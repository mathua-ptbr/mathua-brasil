# Aliasing

O aliasing ocorre quando um sinal é amostrado de forma lenta demais. As frequências altas passam, então, a aparecer como frequências mais baixas nos dados amostrados.

## O limite de Nyquist

A frequência de Nyquist é metade da taxa de amostragem. Frequências acima dela não podem ser representadas de forma inequívoca.

Para evitar o aliasing, amostre mais rápido que o dobro da maior frequência do sinal.

O limite é uma propriedade do processo de amostragem, não do algoritmo de reconstrução.

## Frequências dobradas

Uma frequência \(f\) amostrada a \(f_s\) aparece em \(|f-kf_s|\) para um número inteiro \(k\) que a traga para baixo da frequência de Nyquist.

O alias não é uma frequência física mais baixa. São as mesmas amostras interpretadas a uma frequência diferente.

Duas frequências diferentes podem produzir amostras idênticas, de modo que o sinal original não pode ser recuperado sem mais informações.

## Como evitar o aliasing

Um filtro anti-aliasing remove as frequências acima da frequência de Nyquist antes da amostragem. Aumentar a taxa de amostragem também eleva o limite.

Uma vez que o aliasing ocorreu, nenhum pós-processamento consegue, em geral, separar as frequências dobradas.

Uma taxa de amostragem mais alta custa armazenamento e energia, por isso o filtro e a taxa são escolhidos em conjunto.
