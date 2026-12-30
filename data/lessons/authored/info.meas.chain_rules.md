# Regras da cadeia para entropia e informação

A regra da cadeia expande a entropia de uma sequência ou de uma tupla condicional em uma soma de entropias condicionais unidimensionais. É a identidade algébrica exata por trás dos limites de codificação de fonte, das decomposições de informação mútua e da taxa de entropia de um processo estocástico.

## Regra da cadeia para entropia de bloco

Para qualquer sequência finita $X_1,\dots,X_n$ em alfabetos finitos, a probabilidade conjunta se fatora como $p(x^n)=\prod_{i=1}^n p(x_i\mid x^{i-1})$, em que $x^{i-1}=(x_1,\dots,x_{i-1})$. Aplicando $-\log_2$ e tomando a esperança, obtém-se
$$H(X_1,\dots,X_n)=\sum_{i=1}^n H(X_i\mid X^{i-1}),$$
com a convenção $H(X_1\mid\varnothing)=H(X_1)$. Se as variáveis forem independentes, os termos condicionais se reduzem a $H(X_i)$ e a entropia de bloco é a soma das entropias marginais.

## Regras da cadeia condicionais para entropia conjunta e condicional

Condicionar todas as entropias à mesma variável $Z$ preserva o argumento telescópico, pois $p(x^n,y\mid z)=\prod p(x_i\mid x^{i-1},y,z)p(y\mid z)$. As regras resultantes incluem
$$H(X,Y\mid Z)=H(X\mid Z)+H(Y\mid X,Z)$$
e, mais geralmente, $H(X_1,\dots,X_n\mid Z)=\sum H(X_i\mid X^{i-1},Z)$. Essas identidades valem sempre que os eventos condicionantes relevantes tiverem probabilidade positiva, e os valores estendidos são tratados por continuidade.

## Regra da cadeia para informação mútua e consequências de bloco

A informação mútua é uma diferença de entropias, então a regra da cadeia se transfere para ela. Expandir $H(X_1,X_2,Y)$ em duas ordens fornece
$$I(X_1,X_2;Y)=I(X_1;Y)+I(X_2;Y\mid X_1).$$
Iterando, obtém-se $I(X^n;Y)=\sum_i I(X_i;Y\mid X^{i-1})$. Para uma fonte iid com entropia de símbolo $h$ bits, a entropia de bloco de $n$ símbolos é $nh$ bits, que é a forma de comprimento finito da taxa de codificação de fonte $h$ bits por símbolo.

## Dedução

Fatore a probabilidade de bloco como $p(x^n)=\prod_{i=1}^n p(x_i\mid x^{i-1})$ e aplique $-\log_2$. Tomando a esperança, obtém-se
$$H(X_1,\dots,X_n)=\sum_{i=1}^n H(X_i\mid X^{i-1}),$$
porque cada parcela calcula a média de $-\log_2 p(X_i\mid X^{i-1})$. Condicionar cada fator a $Z$ preserva a fatoração triangular, de modo que $H(X,Y\mid Z)=H(X\mid Z)+H(Y\mid X,Z)$. Expandir a entropia conjunta em duas ordens e subtrair fornece $I(X_1,X_2;Y)=I(X_1;Y)+I(X_2;Y\mid X_1)$.

## Exemplo resolvido

Considere uma fonte iid com distribuição de símbolos $(1/2,1/4,1/4)$. Sua entropia de um único símbolo é $H(X)=1,5$ bits. Para um bloco de quatro símbolos independentes, a regra da cadeia fornece
$$H(X_1,X_2,X_3,X_4)=\sum_{i=1}^4 H(X_i)=4\cdot 1,5=6\text{ bits}.$$
Agora acrescente o condicionamento. Suponha $H(X\mid Z)=2$ bits e $H(X,Y\mid Z)=5$ bits. A regra da cadeia condicional diz que $H(X,Y\mid Z)=H(X\mid Z)+H(Y\mid X,Z)$, logo $H(Y\mid X,Z)=5-2=3$ bits. O mesmo valor é obtido escrevendo a massa conjunta condicional para cada $z$ fixado e somando os dois termos condicionais.

## Contraexemplo

A fórmula aditiva $H(X,Y)=H(X)+H(Y)$ falha sem independência. Seja $X$ um bit honesto e tome $Y=X$. Então $H(X)=H(Y)=1$ bit, mas $H(X,Y)=H(X)=1$ bit, e não 2 bits. Uma versão da expansão que leve em conta a dependência deve incluir o termo condicional $H(Y\mid X)=0$.

### Erro comum

Um erro frequente é abandonar o condicionamento na regra da cadeia para informação mútua e afirmar que $I(X_1,X_2;Y)=I(X_1;Y)+I(X_2;Y)$. Se $X_1=X_2$ é um bit honesto e $Y=X_1$, então o lado esquerdo é 1 bit, enquanto o lado direito é 2 bits. O segundo termo deve ser $I(X_2;Y\mid X_1)$.

## Conceitos relacionados

Esta aula dá continuidade à entropia conjunta e condicional e prepara o terreno para informação mútua, informação mútua condicional e a taxa de entropia de processos estacionários.
