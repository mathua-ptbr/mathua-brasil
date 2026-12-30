# Divergência de Kullback-Leibler e a desigualdade de Gibbs

A entropia relativa, também chamada de divergência de Kullback-Leibler, mede o comprimento esperado extra de código incorrido quando uma distribuição verdadeira $p$ é codificada usando um modelo $q$. A desigualdade de Gibbs afirma que esse custo extra nunca é negativo e é zero apenas quando as distribuições coincidem.

## Definição de entropia relativa

Sejam $p$ e $q$ funções de probabilidade sobre o mesmo alfabeto finito $\mathcal X$ com $p(x)\ll q(x)$, ou seja, $q(x)=0$ implica $p(x)=0$. A divergência KL em bits é
$$D(p\Vert q)=\sum_{x\in\mathcal X}p(x)\log_2\frac{p(x)}{q(x)},$$
com a convenção $0\log_2(0/q)=0$. Se $p(x)>0$ e $q(x)=0$ para algum $x$, então $D(p\Vert q)=+\infty$. A entropia relativa não é uma métrica: não é simétrica e não satisfaz a desigualdade triangular em geral, mas é não negativa e convexa no par $(p,q)$.

## A desigualdade de Gibbs e a positividade estrita

A desigualdade de Gibbs afirma que $D(p\Vert q)\ge 0$, com igualdade se e somente se $p=q$ no suporte comum. Para prová-la, use $\ln u\le u-1$ para $u>0$ com $u=q(x)/p(x)$ no suporte de $p$:
$$-D(p\Vert q)=\sum_x p(x)\ln\frac{q(x)}{p(x)}\le \sum_x p(x)\left(\frac{q(x)}{p(x)}-1\right)=1-1=0.$$
O logaritmo natural fornece nats, e dividir por $\ln 2$ converte para bits. A igualdade em $\ln u\le u-1$ força $u=1$ em todo ponto com $p(x)>0$, logo $p=q$ nesses pontos.

## Regra da cadeia e projeções de informação

A entropia relativa obedece à regra da cadeia
$$D(p_{XY}\Vert q_{XY})=D(p_X\Vert q_X)+\mathbb E_{p_X}\left[D(p_{Y\mid X}\Vert q_{Y\mid X})\right],$$
que decorre ao expandir o logaritmo conjunto em partes marginal e condicional. Tomando $q_{XY}=p_Xp_Y$ recupera-se $I(X;Y)$. Minimizar $D(p\Vert q)$ sobre uma família de modelos $q$ é uma projeção de informação; para restrições de família exponencial, o minimizador coincide com os momentos prescritos e tem a forma de uma distribuição de Gibbs.

## Dedução

Para $p(x)>0$, defina $u=q(x)/p(x)$. A desigualdade $\ln u\le u-1$, com igualdade apenas em $u=1$, fornece no suporte de $p$
$$\sum_x p(x)\ln\frac{q(x)}{p(x)}\le\sum_x p(x)\left(\frac{q(x)}{p(x)}-1\right)=\sum_x q(x)-\sum_x p(x)\le0.$$
Negando e dividindo por $\ln2$ obtém-se $D(p\Vert q)\ge0$ em bits, com igualdade se e somente se $p=q$ no suporte. Expandir o logaritmo conjunto em partes marginal e condicional fornece a regra da cadeia $D(p_{XY}\Vert q_{XY})=D(p_X\Vert q_X)+\mathbb E_{p_X}[D(p_{Y\mid X}\Vert q_{Y\mid X})]$.

## Exemplo resolvido

Sejam $p=(1/4,3/4)$ e $q=(1/2,1/2)$ sobre um alfabeto binário. Então
$$D(p\Vert q)=\frac14\log_2\frac{1/4}{1/2}+\frac34\log_2\frac{3/4}{1/2} = \frac14(-1)+\frac34\log_2\frac32.$$
Numericamente, $\log_2(3/2)=0,584963$, logo $D(p\Vert q)=-0,25+0,438722=0,188722$ bits. O valor é positivo, como exige a desigualdade de Gibbs. Se, em vez disso, o modelo atribuir $q=(1/2,1/2)$ e os dados seguirem $p=(3/4,1/4)$, a divergência é a mesma porque a reetiquetagem binária é simétrica nessa única comparação.

## Contraexemplo

A entropia relativa não é simétrica. Com $p=(1/4,3/4)$ e $q=(1/2,1/2)$, encontramos $D(p\Vert q)=0,188722$ bits. Invertendo os argumentos, obtém-se
$$D(q\Vert p)=\tfrac12\log_2 2+\tfrac12\log_2\frac{2}{3}=0,5-0,292481=0,207519\text{ bits},$$
que é diferente. Assim, tratar a divergência KL como uma distância entre distribuições pode produzir respostas inconsistentes.

### Erro comum

Dois erros comuns são esperar que $D(p\Vert q)$ seja simétrica e escrever $D(p\Vert q)$ sem verificar a condição de continuidade absoluta $p\ll q$. Se $p$ atribui massa positiva onde $q$ atribui zero, a divergência é infinita, e não um número finito grande.

## Conceitos relacionados

Esta aula se apoia em entropia e informação mútua e conduz à desigualdade de Jensen, à desigualdade de processamento de dados e ao teorema de grandes desvios de Sanov.
