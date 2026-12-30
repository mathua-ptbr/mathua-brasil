# Método dos tipos e distribuições empíricas

O método dos tipos agrupa sequências por suas frequências empíricas de símbolos. Embora cada classe de tipo tenha tamanho exponencial, há apenas um número polinomial de tipos, o que transforma cálculos de probabilidade em otimização sobre distribuições empíricas.

## Tipos e classes de tipo

Para uma sequência $x^n=(x_1,\dots,x_n)$ sobre um alfabeto $\mathcal X$, o tipo $P_{x^n}$ é a distribuição empírica $P_{x^n}(a)=\frac1n N(a\mid x^n)$, em que $N(a\mid x^n)$ conta as ocorrências de $a$. A classe de tipo $T(P)$ é o conjunto de todas as sequências com distribuição empírica $P$. Para um tipo com contagens $n_a=nP(a)$, a fórmula da contagem multinomial fornece
$$|T(P)|=\frac{n!}{\prod_{a\in\mathcal X} n_a!}.$$
Para um alfabeto binário com $nP(1)=k$, isso é o coeficiente binomial $\binom nk$. Todas as sequências na mesma classe de tipo compartilham a entropia empírica $H(P)$.

## Número de tipos e tamanho das classes de tipo

O número de tipos distintos de comprimento $n$ sobre um alfabeto de tamanho $m$ é igual ao número de composições fracas de $n$ em $m$ partes:
$$\left|\mathcal P_n\right|=\binom{n+m-1}{m-1}\le (n+1)^m.$$
Essa contagem cresce polinomialmente em $n$, enquanto o número total de sequências $m^n$ cresce exponencialmente. O tamanho de uma classe de tipo satisfaz as cotas exponenciais
$$(n+1)^{-m}2^{nH(P)}\le |T(P)|\le 2^{nH(P)}$$
a menos da fórmula multinomial exata. O fator polinomial é desprezível no expoente para $n$ grande.

## Probabilidade de uma classe de tipo

Sob uma fonte i.i.d. $Q$, a probabilidade de uma sequência $x^n$ depende apenas de seu tipo: $Q^n(x^n)=\prod_a Q(a)^{nP(a)}$. Portanto, a probabilidade de toda a classe de tipo é
$$Q^n(T(P))=|T(P)|\,2^{-n\left(H(P)+D(P\Vert Q)\right)}$$
que é da ordem de $2^{-nD(P\Vert Q)}$ a menos do mesmo fator polinomial. Maximizar a probabilidade sobre os tipos corresponde a minimizar $D(P\Vert Q)$ sobre o conjunto permitido de distribuições empíricas, que é exatamente a otimização no teorema de Sanov.

## Dedução

Para um tipo $P$ com contagens $n_a=nP(a)$, a contagem multinomial fornece $|T(P)|=n!/\prod_a n_a!$, enquanto o número de tipos satisfaz $|\mathcal P_n|=\binom{n+m-1}{m-1}\le (n+1)^m$. As cotas de Stirling fornecem $(n+1)^{-m}2^{nH(P)}\le |T(P)|\le 2^{nH(P)}$. Sob uma fonte i.i.d. $Q$, cada sequência de tipo $P$ tem probabilidade $2^{-n(H(P)+D(P\Vert Q))}$, de modo que multiplicar pelo tamanho da classe fornece $Q^n(T(P))$ da ordem de $2^{-nD(P\Vert Q)}$ a menos do fator polinomial.

## Exemplo resolvido

Considere sequências binárias de comprimento $n=8$ com $k=2$ uns. A classe de tipo tem tamanho
$$\binom82=\frac{8!}{2!\,6!}=28.$$
Sob uma moeda honesta, a probabilidade dessa classe de tipo é $28/2^8=28/256=0,109375$. O número de tipos binários distintos de comprimento 8 é $n+1=9$, o que confere com a fórmula geral $\binom{n+2-1}{2-1}=\binom91=9$. Para um alfabeto ternário com $n=5$, o número de tipos é $\binom{5+3-1}{3-1}=\binom72=21$. O termo exponencial de entropia para o tipo binário é $2^{n h_2(1/4)}=2^{8\cdot0,811278}=2^{6,490225}\approx 89,9$, o que superestima o tamanho real da classe de tipo 28 por um fator polinomial.

## Contraexemplo

A relação exponencial $|T(P)|=2^{nH(P)}$ não é exata. Para $n=8$ e $k=2$, o tamanho binomial exato é 28, enquanto $2^{n h_2(1/4)}\approx 89,9$, um fator de cerca de 3,2. A discrepância vem do prefator polinomial fatorial. Tratar o tamanho como exatamente $2^{nH(P)}$ fornece contagens incorretas para comprimento finito, ainda que esteja correto no expoente quando $n\to\infty$.

### Erro comum

Um erro comum é confundir o número de tipos com o número de sequências ou omitir o coeficiente multinomial ao somar as probabilidades das classes de tipo. Outro erro é usar o expoente da classe de tipo $2^{nH(P)}$ para calcular probabilidades exatas em $n$ pequeno sem o fator de prefixo polinomial.

## Conceitos relacionados

Esta lição se baseia em combinatória e conjuntos típicos e leva ao teorema de Sanov, à codificação universal e ao teste de hipóteses universal.
