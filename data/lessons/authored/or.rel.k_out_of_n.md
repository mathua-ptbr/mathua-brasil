# Confiabilidade de sistemas em série, em paralelo e k-de-n

Um sistema $k$-de-$n$ funciona quando pelo menos $k$ de seus $n$ componentes funcionam. Essa única família inclui sistemas em série ($k = n$), sistemas em paralelo ($k = 1$) e sistemas de votação por maioria ($k$ ligeiramente acima da metade). Para componentes idênticos e independentes com confiabilidade comum $p$, a confiabilidade do sistema é uma probabilidade da cauda binomial. O número esperado de componentes em funcionamento decorre da linearidade da esperança mesmo quando os componentes são diferentes.

## Definição e notação

Sejam $n \ge 1$ componentes com probabilidades de funcionamento independentes $p_i$. Um sistema $k$-de-$n$ opera se pelo menos $k$ componentes operam. Para componentes idênticos com probabilidade comum $p$, o número em funcionamento é $X \sim \mathrm{Binomial}(n,p)$ e a confiabilidade do sistema é
$$R_{k,n}(p) = \Pr(X \ge k) = \sum_{i=k}^{n} \binom{n}{i} p^i (1-p)^{n-i}.$$
Os casos incluem $k = n$, que dá $p^n$ (série), e $k = 1$, que dá $1-(1-p)^n$ (paralelo). Um sistema de maioria em $n$ componentes exige $k = \lfloor n/2 \rfloor + 1$ componentes em funcionamento. O número máximo de falhas de componentes que o sistema tolera é $n - k$.

O número esperado de componentes em funcionamento é
$$\mathbb{E}[X] = \sum_{i=1}^{n} p_i,$$
que se reduz a $np$ quando todos os componentes têm a mesma probabilidade $p$. Para confiabilidade percentual $p_{\%}$, a probabilidade é $p = p_{\%}/100$.

## Hipóteses e dedução

A fórmula binomial de confiabilidade pressupõe que os componentes são independentes, idênticos e têm probabilidade de funcionamento constante $p$ ao longo da missão. Pressupõe que o sucesso do sistema depende apenas da contagem de componentes em funcionamento, não de suas posições ou identidades. Se os componentes tiverem confiabilidades diferentes, é necessário usar a distribuição de Poisson-binomial ou a soma direta sobre subconjuntos, em vez de uma única fórmula binomial. Se as falhas forem correlacionadas, a independência binomial falha.

Para deduzir $R_{k,n}(p)$, somam-se as probabilidades de eventos disjuntos em que exatamente $i$ componentes funcionam. Há $\binom{n}{i}$ maneiras de escolher quais $i$ componentes funcionam, cada configuração tem probabilidade $p^i(1-p)^{n-i}$ por independência e probabilidade idêntica, e o sucesso do sistema é a união sobre $i = k,\dots,n$ desses eventos disjuntos. A soma dá a fórmula da cauda binomial.

Os casos-limite decorrem diretamente: para $k = 0$ a soma inclui $i=0$ e totaliza um; para $k = n$ resta apenas a configuração em que todos funcionam, com probabilidade $p^n$; e para $k=1$ o complemento é o evento em que todos falham, de probabilidade $(1-p)^n$. A linearidade da esperança dá $\mathbb{E}[X] = \sum_i \mathbb{E}[X_i] = \sum_i p_i$ sem qualquer hipótese de independência, porque a esperança de uma soma é sempre aditiva.

O limiar de maioria $k = \lfloor n/2 \rfloor + 1$ é o menor inteiro estritamente maior que $n/2$, garantindo mais componentes em funcionamento do que falhos. Para $n$ ímpar, $n = 2m+1$, tem-se $k = m+1$; para $n$ par, $n = 2m$, uma maioria estrita exige $m+1$, enquanto uma regra de pelo menos metade permitiria empate em $m$.

## Algoritmo e exemplo resolvido

Identifique $n$ e o $k$ exigido, verifique ou suponha a probabilidade idêntica e independente $p$ dos componentes e, em seguida, some os termos binomiais de $i = k$ até $n$ usando combinações, potências $p^i$ e $(1-p)^{n-i}$. Para o número esperado de componentes em funcionamento, multiplique $n$ por $p$ quando forem idênticos. Para a tolerância a falhas, subtraia $k$ de $n$. Use precisão suficiente ou aritmética exata quando as probabilidades estiverem próximas dos limites.

Exemplo resolvido. Um sistema 2-de-3 tem $n = 3$ componentes idênticos e independentes com probabilidade de funcionamento $p = 0,80$. Sua confiabilidade é
$$R_{2,3}(0,8) = \binom{3}{2}(0,8)^2(0,2) + \binom{3}{3}(0,8)^3 = 3 \times 0,64 \times 0,2 + 0,512 = 0,384 + 0,512 = 0,896.$$
Assim, o sistema funciona com probabilidade 0,8960.

Se um sistema tem $n = 50$ componentes independentes, cada um funcionando com probabilidade de 90 por cento, o número esperado em funcionamento é
$$\mathbb{E}[X] = 50 \times 0,90 = 45,00 \text{ componentes}.$$

Para um sistema de maioria em $n = 7$ componentes, o número mínimo exigido de componentes em funcionamento é $k = \lfloor 7/2 \rfloor + 1 = 4$, de modo que o sistema tolera até
$$7 - 4 = 3 \text{ falhas de componentes}.$$

## Contraexemplo

Um sistema 2-de-3 com componentes heterogêneos não pode usar uma única soma binomial com um $p$ comum. Suponha que os componentes tenham confiabilidades 0,9, 0,8 e 0,5. O sistema funciona se exatamente dois ou todos os três funcionarem, com probabilidade
$$p_1p_2(1-p_3) + p_1(1-p_2)p_3 + (1-p_1)p_2p_3 + p_1p_2p_3.$$
Substituindo as três confiabilidades, obtém-se
$$0,9 \times 0,8 \times 0,5 + 0,9 \times 0,2 \times 0,5 + 0,1 \times 0,8 \times 0,5 + 0,9 \times 0,8 \times 0,5 = 0,36 + 0,09 + 0,04 + 0,36 = 0,85.$$
Usar uma média comum $p = (0,9+0,8+0,5)/3 \approx 0,7333$ na fórmula binomial $3p^2-2p^3$ dá cerca de 0,8244, que difere de 0,85, portanto tratar componentes heterogêneos como idênticos é inválido.

Um segundo contraexemplo à independência é a falha correlacionada. Se três componentes estão em um arranjo 2-de-3, mas compartilham uma fonte de alimentação comum que falha com probabilidade 0,1, então a confiabilidade do sistema é limitada por 0,9 vezes a confiabilidade condicional, podendo ser muito menor que o cálculo independente. O modelo binomial ignora falhas de causa comum.

## Erros comuns

Os estudantes frequentemente escrevem a soma começando em $i = k-1$ ou usam desigualdade estrita, o que desloca o limiar em uma unidade. Para 2-de-3, apenas os termos $i=2$ e $i=3$, não $i=1$. Outro erro calcula a confiabilidade apenas como $\binom{n}{k}p^k(1-p)^{n-k}$, contando somente exatamente $k$ componentes em funcionamento e omitindo configurações com mais de $k$ componentes em funcionamento.

Um erro conceitual comum é supor que o número esperado de componentes em funcionamento é $n$ vezes a confiabilidade, ou que a linearidade da esperança exige independência. A linearidade vale independentemente disso, mas a variância e a confiabilidade do sistema precisam da estrutura de dependência. Por fim, os estudantes confundem a tolerância a falhas $n-k$ com o número de componentes falhos permitidos antes da falha do sistema e com $k-1$ nas definições de maioria.

## Conceitos relacionados

O modelo $k$-de-$n$ generaliza os sistemas coerentes em série e em paralelo e usa a distribuição binomial. Sua derivada de confiabilidade se conecta à importância de Birnbaum para sistemas de votação, e sua estrutura sob dependência se conecta à análise de causa comum em árvores de falhas e a diagramas de blocos de confiabilidade.
