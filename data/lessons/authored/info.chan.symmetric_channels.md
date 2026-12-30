# Canais fracamente simétricos e capacidade uniforme

Muitos canais de interesse prático têm linhas que são permutações umas das outras e somas de colunas iguais. Para esses canais fracamente simétricos, a otimização da capacidade se reduz ao cálculo da entropia de uma linha, porque a entrada uniforme é ótima.

## Definição de canal fracamente simétrico

Um canal discreto sem memória com matriz de transição $W(y\mid x)$ é fracamente simétrico quando cada linha de $W$ é uma permutação de qualquer outra linha e todas as somas de colunas $\sum_x W(y\mid x)$ são iguais. Um canal simétrico é o caso especial em que as colunas também são permutações umas das outras. Essas condições de simetria são hipóteses: elas devem ser verificadas antes de aplicar a fórmula curta da capacidade. Um canal com linhas idênticas $(1,0)$ tem linhas que são permutações umas das outras, mas as somas de colunas 2 e 0 são desiguais, portanto não é fracamente simétrico.

## Fórmula da capacidade com entrada uniforme

Para um canal fracamente simétrico com $m=|\mathcal Y|$ saídas e entropia de linha igual $H_{\mathrm{row}}=H(W(\cdot\mid x))$, a entrada uniforme sobre o alfabeto de entrada produz uma distribuição de saída uniforme, porque somas de colunas iguais distribuem a massa total de maneira uniforme. Portanto
$$C=\log_2 m-H_{\mathrm{row}}.$$
O limite superior vale para toda entrada, porque $H(Y)\le\log_2 m$ e $H(Y\mid X)=\sum_x p(x)H(\text{row}_x)=H_{\mathrm{row}}$ é independente de $p(x)$. A entrada uniforme atinge ambos os limites simultaneamente, logo é ótima.

## Entropia de linha e exemplos de capacidade

Para uma linha ternária que é uma permutação de $(1/2,1/4,1/4)$, a entropia de linha é 1 bit e a capacidade é $\log_2 3-1=0,584963$ bits por uso. Para um canal binário simétrico com probabilidade de cruzamento $\epsilon$, a entropia de linha é $h_2(\epsilon)$ e a capacidade é $1-h_2(\epsilon)$. Para um canal sem ruído sobre $m$ símbolos, a linha é determinística com entropia de linha zero e capacidade $\log_2 m$ bits por uso, que é o máximo possível.

## Dedução

Quando cada linha de $W$ é uma permutação de qualquer outra linha, elas compartilham a mesma entropia de linha $H_{\mathrm{row}}$, então $H(Y\mid X)=\sum_x p(x)H_{\mathrm{row}}=H_{\mathrm{row}}$ para toda lei de entrada. Quando todas as somas de colunas são iguais, a entrada uniforme produz $r(y)=\frac1{|\mathcal X|}\sum_x W(y\mid x)$, que é uniforme sobre as $m$ saídas, logo $H(Y)=\log_2 m$. Portanto
$$I(X;Y)=H(Y)-H(Y\mid X)\le\log_2 m-H_{\mathrm{row}},$$
com igualdade para entrada uniforme, e $C=\log_2 m-H_{\mathrm{row}}$.

## Exemplo resolvido

Considere um canal ternário fracamente simétrico cujas linhas são permutações cíclicas de $(1/2,1/4,1/4)$. Cada linha tem entropia
$$H_{\mathrm{row}}=-\tfrac12\log_2\tfrac12-2\cdot\tfrac14\log_2\tfrac14=0,5+0,5=1\text{ bit}.$$
O canal é fracamente simétrico porque cada linha é uma permutação das outras e as somas de colunas são iguais. A capacidade é $\log_2 3-1=1,584963-1=0,584963$ bits por uso. Para um canal binário simétrico com probabilidade de cruzamento $1/4$, a entropia de linha é $h_2(1/4)=0,811278$ bits e a capacidade é $1-0,811278=0,188722$ bits por uso.

## Contraexemplo

O canal com ambas as linhas iguais a $(1,0)$ tem linhas que são permutações umas das outras, mas suas somas de colunas são 2 e 0 e sua capacidade é 0, porque a saída é sempre 0 independentemente da entrada. Aplicar a fórmula da entropia de linha cegamente daria $\log_2 2-0=1$ bit, o que é falso. A hipótese de somas de colunas iguais é o que força a saída uniforme sob entrada uniforme.

### Erro comum

Um erro comum é aplicar $C=\log_2|\mathcal Y|-H_{\mathrm{row}}$ a qualquer matriz cujas linhas pareçam semelhantes sem verificar a condição das somas de colunas. Outro erro é usar o tamanho do alfabeto de saída de apenas uma linha quando algumas colunas nunca são alcançáveis; somas de colunas iguais e positivas são necessárias para que todo o alfabeto de saída esteja ativo.

## Conceitos relacionados

Esta aula se baseia em capacidade de canal e matrizes de canais discretos sem memória e dá suporte a cálculos de capacidade para canais binários simétricos e analogias gaussianas.
