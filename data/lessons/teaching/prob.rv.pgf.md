# Funções geradoras de probabilidade

Esta aula desenvolve a definição, o cálculo principal e a interpretação da ideia.

## Codificando uma distribuição de contagem

Para uma variável aleatória com valores inteiros não negativos, a função geradora de probabilidades é

$$G(s)=E[s^X]=\sum_k P(X=k)s^k.$$

O coeficiente de $s^k$ é a probabilidade de que $X=k$. A função empacota toda a distribuição em uma única expressão, e calculá-la em $s=0$ retorna $P(X=0)$.

O raio de convergência é pelo menos um, porque as probabilidades somam um. Dentro desse raio, a série pode ser derivada termo a termo.

## Derivadas e momentos

Derivar uma vez e substituir $s=1$ fornece a média:

$$G'(1)=E[X].$$

Derivar duas vezes fornece o segundo momento fatorial, de modo que a variância decorre de $G''(1)+G'(1)-G'(1)^2$. Derivadas de ordem superior fornecem momentos fatoriais de ordem superior.

Para uma variável de Bernoulli com probabilidade de sucesso $p$, $G(s)=1-p+ps$. Para uma variável de Poisson com taxa $\lambda$, $G(s)=e^{\lambda(s-1)}$. Essas formas costumam ser mais fáceis de manipular do que as somas correspondentes.

## Somas de contagens independentes

Se $X$ e $Y$ são independentes, a função geradora de $X+Y$ é o produto:

$$G_{X+Y}(s)=G_X(s)G_Y(s).$$

Essa regra do produto é o principal motivo para usar funções geradoras. Ela transforma a convolução de distribuições em multiplicação de funções ordinárias e prova que variáveis de Poisson independentes se somam somando suas taxas.

A mesma ideia se aplica a uma soma aleatória, em que o número de termos é ele próprio aleatório, desde que os termos e a contagem sejam independentes.
