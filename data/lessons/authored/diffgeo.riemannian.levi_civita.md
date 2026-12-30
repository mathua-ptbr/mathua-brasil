# Conexão de Levi-Civita

A conexão de Levi-Civita é a única conexão compatível com uma métrica riemanniana e simétrica em seus índices inferiores. Seus coeficientes locais são os símbolos de Christoffel.

## Definição

Uma conexão afim $\nabla$ associa a campos vetoriais $X,Y$ um campo vetorial $\nabla_XY$ tal que
$$\nabla_{fX+gY}Z=f\nabla_XZ+g\nabla_YZ,\qquad \nabla_X(fY+Z)=X(f)Y+f\nabla_XY+\nabla_XZ.$$
A conexão de Levi-Civita de $(M,g)$ é a única conexão com torção nula,
$$\nabla_XY-\nabla_YX=[X,Y],$$
e compatibilidade com a métrica,
$$X\,g(Y,Z)=g(\nabla_XY,Z)+g(Y,\nabla_XZ).$$
Em coordenadas locais $\nabla_{\partial_i}\partial_j=\sum_k\Gamma^k_{ij}\partial_k$ com
$$\Gamma^k_{ij}=\frac12\sum_{l=1}^n g^{kl}\left(\frac{\partial g_{jl}}{\partial x^i}+\frac{\partial g_{il}}{\partial x^j}-\frac{\partial g_{ij}}{\partial x^l}\right).$$

## Teorema e demonstração

**Teorema.** Em toda variedade riemanniana existe exatamente uma conexão de Levi-Civita. Seus símbolos de Christoffel são simétricos no par inferior e determinam a conexão em coordenadas. Em coordenadas cartesianas no espaço euclidiano todos os símbolos de Christoffel se anulam; em coordenadas curvilíneas eles podem ser não nulos mesmo quando a curvatura se anula.

**Esboço da demonstração.** Suponha que exista uma conexão sem torção e compatível com a métrica. Derive os três emparelhamentos $g(Y,Z)$, $g(Z,X)$ e $g(X,Y)$ na combinação de Koszul
$$Xg(Y,Z)+Yg(Z,X)-Zg(X,Y)$$
e use a compatibilidade com a métrica e a ausência de torção para resolver em relação a $2g(\nabla_XY,Z)$. Isso determina $\nabla_XY$ de forma única porque $g$ é não degenerada. Reciprocamente, defina $\nabla$ a partir da fórmula de Koszul resultante; as regras de Leibniz e a simetria decorrem diretamente, e derivar $g$ recupera a compatibilidade com a métrica. Em coordenadas, a fórmula é a expressão de Christoffel enunciada, e a positividade definida fornece a métrica inversa.

## Exemplo resolvido

No plano euclidiano em coordenadas polares $g=dr^2+r^2d\theta^2$, logo $g_{rr}=1$, $g_{\theta\theta}=r^2$ e $g_{r\theta}=0$. A inversa tem $g^{rr}=1$ e $g^{\theta\theta}=1/r^2$. Então
$$\Gamma^r_{\theta\theta}=\frac12g^{rr}\left(0+0-\frac{\partial r^2}{\partial r}\right)=\frac12(-2r)=-r,$$
e
$$\Gamma^\theta_{r\theta}=\frac12g^{\theta\theta}\frac{\partial g_{\theta\theta}}{\partial r}=\frac12\frac{2r}{r^2}=\frac1r.$$
Em $r=3$ esses valores são $-3$ e $1/3$. Todos os outros símbolos de Christoffel se anulam.

## Contraexemplo

Usar apenas derivadas parciais coordenadas em coordenadas polares fornece uma conexão que não é compatível com a métrica: derivar a métrica euclidiana constante em coordenadas polares produz termos não nulos que a derivada parcial comum não captura. Uma conexão com $\Gamma^k_{ij}\ne\Gamma^k_{ji}$ tem torção não nula e não é a conexão de Levi-Civita.

## Erros comuns

Os símbolos de Christoffel não são componentes de um tensor; eles se anulam em coordenadas cartesianas, mas não em coordenadas polares no mesmo plano plano. Além disso, o fato de os símbolos de Christoffel se anularem em um ponto não implica que a conexão seja plana nas proximidades, porque as derivadas dos símbolos codificam a curvatura.

## Conceitos relacionados

Baseia-se em métricas riemannianas. É usado para transporte paralelo, geodésicas, coordenadas normais e o tensor de curvatura de Riemann.
