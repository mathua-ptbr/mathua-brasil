# Teorema de Sanov e expoentes de grandes desvios

O teorema de Sanov quantifica a raridade exponencial de distribuições empíricas que diferem da lei verdadeira da fonte. Ele identifica a divergência KL como a função de taxa de grandes desvios e explica por que o método dos tipos governa eventos de probabilidade sobre sequências.

## Teorema de Sanov e distribuições empíricas

Sejam $X_1,\dots,X_n$ amostras iid de uma distribuição $Q$ sobre um alfabeto finito $\mathcal X$ e seja $P_{X^n}$ a distribuição empírica. O teorema de Sanov afirma que, para qualquer conjunto $E$ de distribuições de probabilidade cujo fecho está no interior do simplex,
$$-\frac1n\log_2 Q^n\left\{x^n:P_{x^n}\in E\right\}\longrightarrow \min_{P\in E}D(P\Vert Q),$$
onde o expoente está em bits. Equivalentemente, $Q^n(P_{x^n}\approx P)\approx 2^{-nD(P\Vert Q)}$ a menos de fatores polinomiais. A taxa mínima de divergência KL é não negativa e é igual a zero apenas quando a própria lei verdadeira $Q$ pertence a $E$.

## Expoente de grandes desvios e contagem de tipos

A demonstração combina a contagem pelo método dos tipos com a cota polinomial sobre o número de tipos. Cada tipo $P$ tem probabilidade de classe $Q^n(T(P))$ entre $2^{-nD(P\Vert Q)}/(n+1)^m$ e $2^{-nD(P\Vert Q)}$ para um alfabeto de tamanho $m$. Somando sobre o conjunto $E$ de tipos admissíveis, obtém-se no máximo um número polinomial de termos, de modo que o tipo mais próximo de $Q$ em divergência KL domina o decaimento exponencial. Este é o princípio de grandes desvios discreto com velocidade $n$ e função de taxa $D(\cdot\Vert Q)$.

## Sanov em bits e em nats

Mudar a base do logaritmo multiplica a função de taxa por uma constante. Em bits o expoente satisfaz $Q^n(E)\approx 2^{-nD_{\mathrm{bits}}(P^*\Vert Q)}$, enquanto em logaritmos naturais $Q^n(E)\approx e^{-nD_{\mathrm{nats}}(P^*\Vert Q)}$ com $D_{\mathrm{nats}}=D_{\mathrm{bits}}\ln 2$. A ordem importa: a divergência é $D(\text{empírica}\Vert\text{verdadeira})$, não $D(\text{verdadeira}\Vert\text{empírica})$, e essas diferem porque a divergência KL é assimétrica. Escolher a ordem errada fornece a taxa exponencial errada.

## Exemplo resolvido

Seja a fonte verdadeira Bernoulli com parâmetro $p=1/4$ e considere o tipo empírico $q=1/2$. Em bits a taxa de Sanov é
$$D(q\Vert p)=\tfrac12\log_2\frac{1/2}{1/4}+\tfrac12\log_2\frac{1/2}{3/4}=\tfrac12(1)+\tfrac12\log_2\frac23.$$
Como $\log_2(2/3)=-0.584963$, isso é igual a $0.5-0.292481=0.207519$ bits. Para uma amostra de comprimento $n=10$ o expoente é $10\cdot0.207519=2.07519$ bits. Como verificação exata de fronteira, o evento de que todas as 10 retiradas sejam uns tem distribuição empírica $q=1$ e taxa $D(1\Vert1/4)=\log_2 4=2$ bits, dando expoente 20 bits e probabilidade exata $(1/4)^{10}=2^{-20}$.

## Contraexemplo

Trocar os argumentos na taxa de Sanov fornece um número diferente. Para $p=1/4$ verdadeiro e $q=1/2$ empírico, encontramos $D(q\Vert p)=0.207519$ bits. Invertendo-os, obtém-se
$$D(p\Vert q)=\tfrac14\log_2\tfrac12+\tfrac34\log_2\tfrac32=-0.25+0.438722=0.188722\text{ bits}.$$
Os dois expoentes diferem, então usar $D(p\Vert q)$ quando $q$ é a distribuição empírica produz uma taxa de grandes desvios incorreta. A lei empírica é sempre o primeiro argumento e a lei verdadeira, o segundo.

### Erro comum

Um erro comum é pensar no teorema de Sanov como fornecendo uma probabilidade exata $2^{-nD(q\Vert p)}$ para cada tipo, em vez de uma taxa exponencial com correção polinomial proveniente da contagem de classes de tipo. Outro erro é usar a simetria cíclica da divergência KL ou esquecer a conversão de base entre bits e nats. O teorema também exige que a lei verdadeira seja positiva sobre o alfabeto, de modo que nenhum tipo empírico possa ter divergência infinita.

## Conceitos relacionados

Esta aula se baseia no método dos tipos e na divergência KL e se conecta a grandes desvios, ao teorema de Cramér e à redundância da codificação universal de fonte.
