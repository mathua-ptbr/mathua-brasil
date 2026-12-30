# Aplicações polinomiais e morfismos

Um morfismo entre variedades afins é uma aplicação cujas funções coordenadas são funções polinomiais regulares. Essas aplicações se compõem e incluem isomorfismos entre variedades, e transformam a categoria das variedades afins no oposto da categoria das álgebras reduzidas finitamente geradas. Essa contravariância é prática: para provar que duas variedades não são isomorfas, muitas vezes basta comparar seus anéis de coordenadas.

## Definições e hipóteses

Sejam $X\subset\mathbb{A}^n_k$ e $Y\subset\mathbb{A}^m_k$ conjuntos algébricos afins. Uma aplicação polinomial $F:X\to Y$ é uma aplicação da forma
$$F(P)=(f_1(P),\dots,f_m(P))$$
onde $f_1,\dots,f_m\in k[x_1,\dots,x_n]$ e $F(X)\subset Y$. Um morfismo de variedades afins é uma tal aplicação polinomial. Ele é um isomorfismo se existe uma aplicação polinomial $G:Y\to X$ com $G\circ F=\operatorname{id}_X$ e $F\circ G=\operatorname{id}_Y$.

**Definição.** Um morfismo dominante $F:X\to Y$ é aquele cuja imagem é densa na topologia de Zariski em $Y$. Para variedades afins sobre um corpo, a dominância é equivalente à injetividade de $F^*:k[Y]\to k[X]$. O grau de um morfismo dominante entre curvas afins integrais é o grau da extensão de corpos $[k(X):F^*k(Y)]$.

## Teorema e demonstração

**Teorema.** O funtor contravariante $X\mapsto k[X]$ estabelece uma anti-equivalência entre as variedades afins sobre $k$ e as $k$-álgebras reduzidas finitamente geradas. Todo morfismo $F:X\to Y$ induz um homomorfismo de $k$-álgebras
$$F^*:k[Y]\to k[X],\qquad \bar{g}\mapsto \bar{g}\circ F,$$
e todo homomorfismo de $k$-álgebras $\varphi:k[Y]\to k[X]$ provém de um único morfismo $F:X\to Y$.

**Esboço da demonstração.** Escolha geradores de $k[Y]$ representados por funções polinomiais $g_1,\dots,g_m$. Dado $\varphi$, defina $f_i=\varphi(\bar{g}_i)\in k[X]$, levante cada $f_i$ a um polinômio $\tilde{f}_i\in k[x_1,\dots,x_n]$ e defina $F(P)=(\tilde{f}_1(P),\dots,\tilde{f}_m(P))$. As relações de quociente de $Y$ valem em $F(P)$ porque $\varphi$ respeita o ideal que define $Y$, logo $F(X)\subset Y$. A unicidade segue porque dois morfismos com o mesmo pullback coincidem em todas as funções coordenadas e, portanto, em todos os pontos. A composição de morfismos corresponde à composição invertida das aplicações de álgebras, o que é exatamente a contravariância. Essa derivação reduz questões geométricas de isomorfismo a apresentações algébricas.

O grau de um morfismo é multiplicativo sob composição de aplicações dominantes porque os graus de extensões de corpos se multiplicam em torres.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Defina $F:\mathbb{A}^1_k\to\mathbb{A}^2_k$ por $F(t)=(t^2,t^3)$. Sua imagem está contida na cúspide $C=V(y^2-x^3)$ porque $t^6-t^6=0$. A aplicação induzida $F^*:k[C]\to k[t]$ envia $\bar{x}\mapsto t^2$ e $\bar{y}\mapsto t^3$. A subálgebra $k[t^2,t^3]$ é estritamente menor que $k[t]$ porque $t$ não é um polinômio em $t^2$ e $t^3$. Logo, $F$ não é um isomorfismo sobre sua imagem, ainda que seja bijetora fora da origem singular.

**Contraexemplo.** Sobre $\mathbb{F}_p$, o morfismo de Frobenius $Fr:\mathbb{A}^1\to\mathbb{A}^1$ definido por $t\mapsto t^p$ é bijetor nos $p$ pontos da reta afim. Ele não é um isomorfismo porque $Fr^*:k[t]\to k[t]$ envia $t\mapsto t^p$ e não é sobrejetor: $t$ não é um polinômio em $t^p$. A bijetividade nos pontos, portanto, não implica um isomorfismo de variedades.

**Erro comum.** Um estudante pode tentar inverter $F(t)=(t^2,t^3)$ escrevendo $t=y/x$ e tratando $y/x$ como uma função regular na cúspide. O quociente $y/x$ é apenas uma função racional e tem um polo ou valor indeterminado na origem. A regularidade exige que a inversa provenha de um polinômio no anel de coordenadas $k[t^2,t^3]$, o que nenhum elemento fornece.

## Conceitos relacionados

Esta aula se apoia em anéis de coordenadas e nos fundamentos de categorias. Ela se conecta a aplicações racionais e equivalência birracional, explosões (blow-ups) e ao estudo de curvas singulares.
