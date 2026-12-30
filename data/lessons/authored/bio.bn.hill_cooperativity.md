# Ligação cooperativa e a função de Hill

Quando várias moléculas de ligante se ligam a uma macromolécula com cooperatividade positiva, a ligação torna-se mais acentuada do que uma hipérbole simples. A função de Hill é uma hipérbole retangular fenomenológica no ligante elevado a uma potência. Ela descreve a fração de sítios ocupados em função da concentração de ligante e introduz o coeficiente de Hill como medida de cooperatividade e ultrasensibilidade.

## Hipóteses do modelo

Seja $S\ge 0$ a concentração de ligante ou substrato. A função de ligação de Hill é $\theta(S)=\frac{S^n}{K_d^n+S^n}$, em que $K_d>0$ é a constante de dissociação aparente que fornece a meia saturação e $n>0$ é o coeficiente de Hill. Para ligação cooperativa real, $n$ costuma estar entre um e o número de sítios de ligação, mas, como modelo matemático, qualquer $n$ positivo é permitido. A função é uma ocupação normalizada entre zero e um, com $n=1$ recuperando a ligação hiperbólica do tipo Michaelis-Menten. O modelo é de equilíbrio, supõe que não há heterogeneidade de sítios de ligação além do expoente de Hill e despreza flutuações de amostra finita.

## Função de ligação de Hill

Para $S\ge 0$, a ocupação de Hill é $\theta(S)=\frac{S^n}{K_d^n+S^n}$. Em $S=0$, a ocupação é zero; quando $S\to\infty$, a ocupação tende a um. Em $S=K_d$, temos $S^n=K_d^n$ e $\theta=1/2$ para todo $n>0$, de modo que $K_d$ é a constante de meia saturação. Para $n=1$, a fórmula se reduz a $\theta=S/(K_d+S)$, uma hipérbole retangular. Para $n>1$, a curva é sigmoidal em um gráfico de log-concentração: suave em $S$ baixo, acentuada em torno de $K_d$ e saturante em $S$ alto. Para $n<1$, a curva é mais plana que a hipérbole e representa cooperatividade negativa ou heterogeneidade de sítios. O denominador $K_d^n+S^n$ nunca é zero para $K_d>0$ e $S\ge 0$.

## Dedução

### Meia saturação e coeficiente de Hill

Para encontrar o substrato que fornece uma fração $f\in(0,1)$ de ocupação, resolva $f=\frac{S^n}{K_d^n+S^n}$. Reorganizando, obtém-se $fK_d^n+fS^n=S^n$, logo $S^n=fK_d^n/(1-f)$ e $S=K_d\left(\frac{f}{1-f}\right)^{1/n}$. Isso confirma $S=K_d$ em $f=1/2$. Em um gráfico logarítmico, defina $x=\ln(S/K_d)$ e $y=\ln(\theta/(1-\theta))$. Como $\theta/(1-\theta)=(S/K_d)^n$, obtemos $y=nx$. O coeficiente de Hill $n$ é, portanto, a inclinação do gráfico logit-log, e uma inclinação mais acentuada indica comutação mais abrupta em um intervalo de concentração mais estreito. Na prática, coeficientes de Hill aparentes podem ser ajustados a partir de dados mesmo quando o mecanismo subjacente não é de sítios independentes simples.

## Sensibilidade logarítmica e ultrasensibilidade

A sensibilidade logarítmica local é $\frac{d\ln\theta}{d\ln S}$. Derive $\theta=\frac{S^n}{K_d^n+S^n}$ usando a regra do quociente: $\frac{d\theta}{dS}=\frac{n S^{n-1}K_d^n}{(K_d^n+S^n)^2}=\frac{n\theta(1-\theta)}{S}$. Multiplicando por $S/\theta$, obtém-se $\frac{d\ln\theta}{d\ln S}=n(1-\theta)$. Em ocupação baixa, $\theta\ll 1$, a sensibilidade tende a $n$, o que significa que uma variação fracionária no ligante produz uma variação fracionária $n$ vezes maior na ocupação. Na meia saturação, $\theta=1/2$, a sensibilidade é $n/2$. À medida que a ocupação satura, a sensibilidade cai a zero. Essa amplificação de sensibilidade é a base dos interruptores ultrasensíveis na sinalização e na regulação gênica.

## Exemplo resolvido

Tome $S=9$, $K_d=3$ e $n=2$. Então $S^2=81$ e $K_d^2=9$, logo $\theta=\frac{81}{9+81}=\frac{81}{90}=0,9$, ou 90 por cento de ocupação. Em $S=3=K_d$, a ocupação é 50 por cento. A sensibilidade em $S=9$ é $\frac{d\ln\theta}{d\ln S}=n(1-\theta)=2(1-0,9)=0,2$, de modo que, perto da saturação, a ocupação responde fracamente a mais ligante. Para atingir 80 por cento de ocupação com $K_d=3$ e $n=2$, resolva $S=3\left(\frac{0,8}{0,2}\right)^{1/2}=3\sqrt{4}=6$. Com 80 por cento de ocupação, a sensibilidade é $2(0,2)=0,4$.

## Contraexemplo e limitações

A função de Hill é um ajuste fenomenológico; o coeficiente de Hill não é necessariamente o número de sítios de ligação. Para uma proteína com quatro subunidades, o expoente ajustado pode ser 1,5 ou 3, dependendo das interações. O modelo também supõe equilíbrio e nenhuma dependência do tempo ou de transições movidas por ATP. Para $n<1$, a fórmula ainda produz uma curva com $K_d$ bem definido, mas a cooperatividade aparente é negativa, o que pode surgir de sítios heterogêneos ou de múltiplos estados de afinidade. Por fim, a inclinação log-log $n$ se aplica apenas à forma de Hill; um modelo mais detalhado com sítios finitos tem um polinômio de ligação exato diferente, e ajustar um expoente de Hill em um intervalo limitado de concentração pode superestimar a cooperatividade.

### Erro comum

Os estudantes frequentemente pensam que o coeficiente de Hill deve ser igual ao número de sítios de ligação ou chamam $K_d$ de concentração de ligante com 90 por cento de ocupação. Ela é a concentração de meia saturação para todo $n$. Outro erro é escrever $\theta=S^n/(K_d+S^n)$ sem elevar $K_d$ à mesma potência; isso quebra a propriedade $\theta(K_d)=1/2$. Por fim, podem calcular a sensibilidade como $n\theta$ em vez de $n(1-\theta)$, o que a faz aumentar em direção à saturação em vez de cair a zero.

## Conceitos relacionados

Esta aula se apoia na cinética de Michaelis-Menten e em logaritmos. Ela conduz a interruptores genéticos, ao repressilator e a respostas de limiar cooperativas na sinalização celular.
