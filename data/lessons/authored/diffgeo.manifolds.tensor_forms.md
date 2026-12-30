# Fibrados de tensores e formas diferenciais

Os fibrados de tensores reúnem objetos multilineares sobre uma variedade, e as formas diferenciais são sua parte alternada. A alternância reduz componentes e torna o produto wedge e os pullbacks computáveis.

## Definição

Para uma variedade suave $n$-dimensional $M$, um campo tensorial de tipo $(r,s)$ é uma seção suave de $(TM)^{\otimes r}\otimes(T^*M)^{\otimes s}$, cuja fibra em $p$ tem dimensão $n^{r+s}$. Uma $k$-forma diferencial é uma seção suave de $\Lambda^kT^*M$, onde a fibra consiste em aplicações $k$-lineares alternadas em $T_pM$. Em coordenadas
$$\omega=\sum_{i_1<\cdots<i_k}\omega_{i_1\cdots i_k}\,dx^{i_1}\wedge\cdots\wedge dx^{i_k},$$
com componentes antissimétricas. A derivada exterior $d:\Omega^k(M)\to\Omega^{k+1}(M)$ é definida pela fórmula alternada padrão envolvendo derivadas e colchetes de Lie.

## Teorema e demonstração

**Teorema.** A fibra $\Lambda^k(T_p^*M)$ tem dimensão $\binom nk$, que é zero para $k>n$. Para formas de graus $p$ e $q$,
$$\alpha\wedge\beta=(-1)^{pq}\beta\wedge\alpha.$$
A derivada exterior satisfaz $d^2=0$ e $d(\alpha\wedge\beta)=d\alpha\wedge\beta+(-1)^p\alpha\wedge d\beta$, e aplicações suaves satisfazem $F^*(d\alpha)=d(F^*\alpha)$.

**Esboço da demonstração.** Escolha uma base de covetores $e^1,\dots,e^n$. Uma base de $\Lambda^k$ consiste em wedges crescentes $e^{i_1}\wedge\cdots\wedge e^{i_k}$, pois repetições se anulam e reordenações mudam apenas o sinal. Contar $k$-uplas crescentes dá $\binom nk$. Trocar duas 1-formas adjacentes gera um sinal negativo, então mover uma $p$-forma além de uma $q$-forma dá $(-1)^{pq}$. Em coordenadas, $d^2=0$ porque as derivadas parciais comutam, e a naturalidade decorre da regra da cadeia.

## Exemplo resolvido

Em $\mathbb R^4$, o espaço das 2-formas tem base de tamanho $\binom42=6$. Em $\mathbb R^3$, tome $\alpha=2\,dx+3\,dy$ e $\beta=4\,dx+5\,dy$. Então
$$\alpha\wedge\beta=(2\cdot5-3\cdot4)\,dx\wedge dy=(10-12)\,dx\wedge dy=-2\,dx\wedge dy.$$
O coeficiente é o determinante da matriz $2\times2$ de coeficientes.

## Contraexemplo

O tensor $dx\otimes dx$ é um 2-tensor simétrico não nulo, enquanto $dx\wedge dx=0$ porque as formas são alternadas. Além disso, $dx^1\wedge dx^2=-dx^2\wedge dx^1$, então tratar o produto wedge como comutativo está errado. Uma $k$-forma com $k>n$ é identicamente nula.

## Erros comuns

Os estudantes frequentemente tratam as componentes de uma $k$-forma como funções independentes de todos os índices. Apenas as tuplas crescentes de índices são independentes. Outro erro é omitir o sinal $(-1)^p$ na regra de Leibniz graduada ou o fator $(-1)^{pq}$ na comutatividade graduada.

## Conceitos relacionados

Baseia-se no fibrado cotangente, nos espaços tensoriais multilineares e nos pullbacks. Conduz às derivadas de Lie, ao teorema de Frobenius e às formas de curvatura em fibrados.
