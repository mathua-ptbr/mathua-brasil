# O teste t pareado

O teste t pareado compara duas medições feitas na mesma unidade. Cada par produz uma diferença, e o teste pergunta se a média das diferenças é zero.

## Observações pareadas

Medições antes e depois são pareadas. Uma leitura da mesma pessoa sob dois tratamentos é pareada. O pareamento remove a variação entre as unidades, o que frequentemente torna o teste mais sensível.

Os pares devem permanecer juntos. Tratar observações pareadas como duas amostras independentes descarta o pareamento e fornece o erro padrão errado.

## Escores de diferença

Para cada par, subtraia uma medição da outra. Se o valor antes é $b$ e o valor depois é $a$, use $d = a - b$.

A média amostral das diferenças é $\bar{d}$. Uma média das diferenças positiva significa que a segunda medição tende a ser maior. Uma média das diferenças negativa significa que a primeira tende a ser maior.

## A estatística t pareada

Seja $s_d$ o desvio padrão das diferenças e $n$ o número de pares. A estatística de teste é

$$t = \frac{\bar{d}}{s_d / \sqrt{n}}.$$

Os graus de liberdade são $n - 1$. O cálculo é o teste t de uma amostra aplicado aos escores de diferença.
