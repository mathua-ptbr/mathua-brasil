# Desigualdades de Jensen e log-soma na teoria da informação

A convexidade do logaritmo negativo fornece a desigualdade de Jensen, e uma comparação de duas linhas de $\ln u$ com $u-1$ produz a desigualdade de log-soma. Ambas as desigualdades sustentam a concavidade da entropia, a subaditividade e a não negatividade da divergência KL.

## Concavidade da entropia e a desigualdade de Jensen

A entropia é côncava no simplex de probabilidade: para distribuições $p$ e $q$ e $\lambda\in[0,1]$,
$$H(\lambda p+(1-\lambda)q)\ge \lambda H(p)+(1-\lambda)H(q).$$
Esta é a desigualdade de Jensen aplicada à função côncava $\phi(t)=-t\log_2 t$, pois $H(p)=\sum_x\phi(p(x))$. De modo mais geral, para uma distribuição de probabilidade sobre combinações convexas, $\phi(\mathbb E Z)\ge\mathbb E\phi(Z)$ quando $\phi$ é côncava. A diferença é zero apenas se todas as distribuições misturadas coincidirem no suporte envolvido.

## A desigualdade de log-soma

Para sequências não negativas $a_i$ e estritamente positivas $b_i$, a desigualdade de log-soma afirma que
$$\sum_i a_i\log_2\frac{a_i}{b_i}\ge \left(\sum_i a_i\right)\log_2\frac{\sum_i a_i}{\sum_i b_i},$$
com $0\log_2 0=0$. Dividindo por $\sum_i a_i$, a afirmação se reduz à desigualdade de Gibbs para as distribuições normalizadas $a_i/\sum a$ e $b_i/\sum b$. É a desigualdade que controla o passo de mudança exponencial de medida no teorema de Sanov e na cota de Chernoff.

## Consequências para o processamento de dados e a convexidade

Aplicando a desigualdade de log-soma às probabilidades conjuntas e marginais, obtêm-se a subaditividade e a não negatividade da divergência KL. Ela também mostra que $D(p\Vert q)$ é convexa no par $(p,q)$: para misturas $p_\lambda=\lambda p_1+(1-\lambda)p_2$ e $q_\lambda=\lambda q_1+(1-\lambda)q_2$, tem-se $D(p_\lambda\Vert q_\lambda)\le \lambda D(p_1\Vert q_1)+(1-\lambda)D(p_2\Vert q_2)$. Quando $p$ é fixo, a divergência é linear em $p$ e convexa em $q$.

## Dedução

A função $\phi(t)=-t\log_2 t$ é côncava em $[0,1]$. Para uma mistura $p_\lambda=\lambda p+(1-\lambda)q$,
$$H(p_\lambda)=\sum_x\phi(\lambda p(x)+(1-\lambda)q(x))\ge\lambda H(p)+(1-\lambda)H(q),$$
que é a desigualdade de Jensen. Para a desigualdade de log-soma, aplique a desigualdade de Gibbs às sequências normalizadas $a_i/A$ e $b_i/B$ com $A=\sum_i a_i$ e $B=\sum_i b_i$:
$$0\le\sum_i\frac{a_i}{A}\log_2\frac{a_i/A}{b_i/B}=\frac1A\sum_i a_i\log_2\frac{a_i B}{b_i A},$$
e, multiplicando por $A$, obtém-se $\sum_i a_i\log_2(a_i/b_i)\ge A\log_2(A/B)$.

## Exemplo resolvido

Misture as distribuições binárias $p=(1/4,3/4)$ e $q=(3/4,1/4)$ com peso $\lambda=1/2$. A mistura é $r=(1/2,1/2)$ com entropia $H(r)=1$ bit. A entropia média é
$$\tfrac12 H(1/4)+\tfrac12 H(3/4)=H(1/4)=h_2(1/4)=0{,}811278\text{ bits}.$$
Assim, a diferença de concavidade é $1-0{,}811278=0{,}188722$ bits, que é não negativa, como Jensen exige. Como segunda verificação, tome $a=(1,2)$ e $b=(2,1)$ na desigualdade de log-soma. O lado esquerdo é $1\log_2(1/2)+2\log_2(2)=-1+2=1$ bit, enquanto o lado direito é $3\log_2(3/3)=0$ bit, logo $1\ge 0$ vale com folga positiva.

## Contraexemplo

A concavidade da entropia não torna a entropia uma função convexa no simplex, e a desigualdade de Jensen se inverte para funções côncavas. Um estudante que escreve $H(\lambda p+(1-\lambda)q)\le \lambda H(p)+(1-\lambda)H(q)$ para misturas iguais pode testar as distribuições de dois pontos acima e obter $1\le 0{,}811278$, o que é falso.

### Erro comum

Um erro comum é aplicar a desigualdade de Jensen a $H$ com o sentido da função convexa ou usar a desigualdade de log-soma com $b_i$ negativos. A desigualdade exige $b_i>0$ onde $a_i>0$ e $a_i\ge 0$, e o sentido para a entropia côncava é que a entropia da mistura é pelo menos a média.

## Conceitos relacionados

Esta aula se baseia na divergência KL e na desigualdade de Gibbs e prepara as desigualdades de condicionamento, a desigualdade de processamento de dados e os argumentos de máxima entropia.
