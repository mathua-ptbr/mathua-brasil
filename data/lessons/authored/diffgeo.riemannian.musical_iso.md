# Isomorfismos musicais

Uma métrica riemanniana identifica os espaços tangente e cotangente ao baixar e levantar índices. Esses mapas são isomorfismos de fibrados inversos entre si e tornam o gradiente independente de coordenadas.

## Definição

Em cada ponto de uma variedade riemanniana $(M,g)$, o mapa bemol
$$\flat:T_pM\to T_p^*M,\qquad v\mapsto g_p(v,\cdot),$$
leva $v$ ao co-vetor $w\mapsto g_p(v,w)$. Seu inverso é o mapa sustenido $\sharp:T_p^*M\to T_pM$. Em coordenadas, se $v=v^j\partial_j$ então $(v^\flat)_i=g_{ij}v^j$, e se $\alpha=\alpha_i\,dx^i$ então $(\alpha^\sharp)^j=g^{ij}\alpha_i$. O gradiente de uma função suave é $\operatorname{grad}f=(df)^\sharp$.

## Teorema e demonstração

**Teorema.** Como $g_p$ é definida positiva, $\flat_p$ é um isomorfismo e seu inverso sustenido é suave, de modo que
$$\sharp\circ\flat=\mathrm{id}_{TM},\qquad \flat\circ\sharp=\mathrm{id}_{T^*M}.$$
Ambos os mapas são naturais sob isometrias: se $F:(M,g)\to(N,h)$ é uma isometria então $F_*(v^\flat)=(F_*v)^\flat$. Em particular, a norma ao quadrado é preservada quando os índices são levantados ou baixados.

**Esboço da demonstração.** Se $v^\flat=0$, então $g_p(v,v)=0$, logo a definição positiva força $v=0$. Assim, $\flat_p$ é injetor entre espaços de mesma dimensão $n$ e é um isomorfismo. Sua matriz em coordenadas é $(g_{ij})$, que é invertível com inversa $(g^{ij})$ porque $\det(g_{ij})>0$. A suavidade decorre do fato de que as entradas da inversa são funções racionais suaves de $g_{ij}$ com determinante não nulo. A naturalidade decorre de $g(v,w)=\alpha(w)$ sob uma isometria.

## Exemplo resolvido

Em $\mathbb R^2$, seja $g=\operatorname{diag}(2,3)$ e $v=(4,5)=4\partial_x+5\partial_y$. Baixar os índices dá
$$v^\flat=(2\cdot4,3\cdot5)=(8,15).$$
Levantar os índices novamente com $g^{-1}=\operatorname{diag}(1/2,1/3)$ dá
$$(v^\flat)^\sharp=\left(\frac82,\frac{15}{3}\right)=(4,5)=v.$$
Para $f(x,y)=x^2+y^2$, $df=(2x,2y)$, então o gradiente nessa métrica é $(x/2,y/3)$.

## Contraexemplo

Se $g=\operatorname{diag}(1,0)$ então o vetor não nulo $v=(0,1)$ tem $v^\flat=0$. Assim, $\flat$ não é injetor e não tem inverso, de modo que o sustenido não pode ser definido. Uma métrica lorentziana $\operatorname{diag}(1,-1)$ é não degenerada e fornece um isomorfismo, mas pode atribuir comprimento ao quadrado negativo ou nulo a vetores não nulos.

## Erros comuns

Não se deve dividir componente a componente por $g_{ii}$ quando a matriz da métrica não é diagonal; é necessária a matriz inversa completa $g^{ij}$. Além disso, o gradiente levanta índices usando $g^{-1}$ enquanto $df$ os baixa; eles não são a mesma tupla de coordenadas.

## Conceitos relacionados

Baseia-se em métricas riemannianas. É usado em equações de geodésicas, coordenadas normais e tensores de curvatura com índices levantados e baixados.
