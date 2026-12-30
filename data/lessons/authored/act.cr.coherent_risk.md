# Axiomas de Artzner e medidas de risco coerentes

Uma medida de risco coerente satisfaz quatro axiomas que capturam requisitos básicos para o capital de risco: monotonicidade, invariância por translação, homogeneidade positiva e subaditividade. Esses axiomas garantem que perdas maiores exigem mais capital, que adicionar um valor determinístico aumenta o capital nesse valor, que escalar uma posição escala o capital e que combinar riscos não aumenta o capital exigido além da soma dos capitais separados. O *expected shortfall* (perda esperada) é a medida de risco coerente canônica, enquanto o Valor em Risco (VaR) falha na subaditividade.

## Invariância por translação e escalonamento

A invariância por translação diz que adicionar uma perda determinística $c$ a uma posição desloca sua medida de risco exatamente em $c$: $\rho(X+c)=\rho(X)+c$. A homogeneidade positiva diz que escalar uma posição por $a\ge0$ escala a medida de risco por $a$: $\rho(aX)=a\rho(X)$. Combinando as duas, obtém-se $\rho(aX+c)=a\rho(X)+c$. Com $\rho(X)=10.000$, escala $a=1,5$ e deslocamento determinístico $c=-2.000$, a medida de risco de $Y=1,5X-2.000$ é $1,5(10.000)-2.000=15.000-2.000=13.000$. Esses dois axiomas tornam o capital de risco homogêneo em unidades e responsivo a certos fluxos de caixa.

## Subaditividade e benefício de diversificação

A subaditividade exige $\rho(X+Y)\le\rho(X)+\rho(Y)$ para todas as variáveis de perda $X,Y$. A diferença $\rho(X)+\rho(Y)-\rho(X+Y)$ é o benefício de diversificação: mede quanto capital é economizado ao reunir dois riscos em uma única carteira. Com capitais individuais $\rho_1=10.000$ e $\rho_2=12.000$ e capital combinado $\rho_{12}=18.000$, o benefício de diversificação é $10.000+12.000-18.000=4.000$. Se o capital combinado excedesse a soma, a desigualdade seria violada e a medida penalizaria a diversificação, como o Valor em Risco pode fazer para riscos descontínuos ou assimétricos.

## Combinações convexas de medidas de risco coerentes

As medidas de risco coerentes são fechadas sob combinações convexas: se $\rho_1$ e $\rho_2$ são coerentes e $w\in[0,1]$, então $\rho=w\rho_1+(1-w)\rho_2$ é coerente. Todos os quatro axiomas são desigualdades lineares preservadas por ponderação não negativa. Com $r_1=10.000$, $r_2=15.000$ e peso $w=0,40$, o valor da medida combinada é $0,40(10.000)+0,60(15.000)=4.000+9.000=13.000$. A monotonicidade também torna a medida sensível à ordenação pontual: se $X\le Y$ certamente, então $\rho(X)\le\rho(Y)$, de modo que aumentar uma perda não pode reduzir o capital exigido.

## Definição e notação

Uma medida de risco $\rho$ sobre um espaço de variáveis de perda é coerente se satisfaz quatro axiomas: monotonicidade ($X\le Y$ implica $\rho(X)\le\rho(Y)$), invariância por translação ($\rho(X+c)=\rho(X)+c$ para $c$ determinístico), homogeneidade positiva ($\rho(aX)=a\rho(X)$ para $a\ge0$) e subaditividade ($\rho(X+Y)\le\rho(X)+\rho(Y)$). A combinação de invariância por translação e homogeneidade positiva dá $\rho(aX+c)=a\rho(X)+c$. O benefício de diversificação para dois riscos é $\rho(X)+\rho(Y)-\rho(X+Y)\ge0$. Uma combinação convexa $w\rho_1+(1-w)\rho_2$ de medidas coerentes com $w\in[0,1]$ também é coerente.

## Hipóteses e escopo

- As variáveis de perda $X,Y$ pertencem a um espaço vetorial comum de variáveis aleatórias integráveis no qual a medida de risco é finita e de valor real.
- As constantes $a\ge0$ e $c\in\mathbb{R}$ são determinísticas, não aleatórias, para a homogeneidade e a invariância por translação.
- Os quatro axiomas de Artzner são exigidos para definir coerência; a invariância por translação e a homogeneidade positiva são frequentemente combinadas em um único axioma afim.
- A subaditividade exige avaliação conjunta no mesmo espaço de probabilidade, de modo que a distribuição conjunta de $X+Y$ esteja bem definida.

## Dedução

A fórmula afim decorre imediatamente de dois axiomas: aplicar a homogeneidade positiva a $aX$ dá $\rho(aX)=a\rho(X)$; em seguida, aplicar a invariância por translação com a constante $c$ dá $\rho(aX+c)=a\rho(X)+c$. A subaditividade reorganiza-se como $\rho(X)+\rho(Y)-\rho(X+Y)\ge0$, o que define o benefício de diversificação. Para combinações convexas, seja $\rho=w\rho_1+(1-w)\rho_2$ com $w\in[0,1]$. A monotonicidade vale porque $w\ge0$ e $1-w\ge0$; a invariância por translação dá $w(\rho_1(X)+c)+(1-w)(\rho_2(X)+c)=\rho(X)+c$; a homogeneidade positiva dá $w a\rho_1(X)+(1-w)a\rho_2(X)=a\rho(X)$; e a subaditividade decorre de $w(\rho_1(X)+\rho_1(Y))+(1-w)(\rho_2(X)+\rho_2(Y))\ge w\rho_1(X+Y)+(1-w)\rho_2(X+Y)$.

## Exemplo resolvido

Translação e escalonamento: seja $\rho(X)=10.000$, $a=1,5$ e $c=-2.000$. Então $\rho(aX+c)=a\rho(X)+c=1,5(10.000)-2.000=13.000$. Subaditividade: se $\rho(X)=10.000$, $\rho(Y)=12.000$ e $\rho(X+Y)=18.000$, o benefício de diversificação é $10.000+12.000-18.000=4.000$, consistente com $\rho(X+Y)\le\rho(X)+\rho(Y)$. Combinação convexa: com $r_1=10.000$, $r_2=15.000$ e $w=0,40$, $0,40(10.000)+0,60(15.000)=13.000$. Como verificação, $w=1$ retorna $10.000$ e $w=0$ retorna $15.000$, de modo que a combinação permanece dentro do intervalo das duas medidas.

## Contraexemplo

O Valor em Risco não é coerente porque falha na subaditividade. Considere duas posições de risco independentes que perdem 100 com probabilidade 0,05 e zero caso contrário. Em $\alpha=0,95$, cada posição tem $\operatorname{VaR}_{0,95}=0$, enquanto a perda combinada é positiva com probabilidade $1-0,95^2=0,0975>0,05$, logo $\operatorname{VaR}_{0,95}(X+Y)=100>0+0$. A subaditividade falha. Outra falha é afirmar que qualquer medida positivamente homogênea e invariante por translação é coerente; o desvio padrão $\sigma(X)$ satisfaz a homogeneidade positiva, mas não a invariância por translação $\sigma(X+c)=\sigma(X)\ne\sigma(X)+c$, e a perda máxima pode falhar na invariância por translação na fronteira se não estiver definida para todos os deslocamentos reais.

## Erro comum

Um erro comum é omitir a restrição de não negatividade $a\ge0$ na homogeneidade positiva; para $a<0$, escalar uma perda por um número negativo inverte seu sinal e não é uma operação de diversificação coerente. Outro erro é tratar o benefício de diversificação como $\rho(X+Y)-\rho(X)-\rho(Y)$ sem o sinal, reportando um benefício negativo sob subaditividade. Em combinações convexas, os estudantes às vezes escrevem pesos que somam algo diferente de um ou permitem pesos negativos; o peso convexo $w\in[0,1]$ exige ambos os pesos não negativos somando um. Por fim, a invariância por translação usa uma constante determinística $c$, não uma variável aleatória.

## Conceitos relacionados

Esta aula baseia-se em *Tail Value-at-Risk* e *expected shortfall* (perda esperada). Ela dá suporte a aplicações posteriores de agregação de risco e capital no domínio.
