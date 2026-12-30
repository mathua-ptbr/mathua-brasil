# Teorema de Gauss-Bonnet

O teorema de Gauss-Bonnet relaciona a integral da curvatura gaussiana com a topologia de uma superfície compacta orientada. Os termos de fronteira codificam a curvatura geodésica e os ângulos dos vértices.

## Definição

Seja $S$ uma superfície suave compacta, conexa e orientada, com fronteira suave $\partial S$ (possivelmente vazia). Seja $K$ sua curvatura gaussiana e $k_g$ a curvatura geodésica da fronteira medida em relação à orientação induzida. A característica de Euler é
$$\chi(S)=2-2g-b$$
para uma superfície de gênero $g$ com $b$ componentes de fronteira. A fronteira é geodésica se $k_g=0$ ao longo dela.

## Teorema e demonstração

**Teorema.** Teorema de Gauss-Bonnet: para uma superfície compacta orientada com fronteira suave,
$$\int_S K\,dA+\oint_{\partial S}k_g\,ds=2\pi\chi(S).$$
Para uma superfície fechada orientada ($b=0$), isso se torna $\int_S K\,dA=4\pi(1-g)$. Se a fronteira é formada por segmentos geodésicos com ângulos externos de giro $\theta_i$, a integral de fronteira é substituída pela soma dos ângulos de giro. O teorema é independente da métrica riemanniana em uma superfície fechada e depende apenas da topologia.

**Esboço da demonstração.** Triangule $S$ por pequenos triângulos geodésicos e aplique a fórmula local de Gauss-Bonnet em cada triângulo: a integral da curvatura mais a integral da curvatura geodésica de fronteira é igual à soma dos ângulos internos menos $\pi$ mais os termos dos vértices. Somando sobre todos os triângulos, a curvatura geodésica ao longo das arestas interiores se cancela porque as arestas são percorridas em sentidos opostos, e as contribuições dos ângulos em cada vértice interior somam $2\pi$. Se há $V$ vértices, $E$ arestas e $F$ faces, o resultado é $2\pi(V-E+F)=2\pi\chi(S)$ para uma triangulação fechada. Com fronteira, as arestas e os vértices de fronteira deixam exatamente os termos de curvatura geodésica de fronteira e de ângulo de giro. Como toda superfície compacta admite tal triangulação, a fórmula vale globalmente. A independência da métrica para superfícies fechadas decorre do fato de que o lado esquerdo é sempre $2\pi\chi(S)$.

## Exemplo resolvido

Para a esfera $S^2$ de raio 2, a curvatura gaussiana é $K=1/4$ e a área é $4\pi R^2=16\pi$, logo
$$\int_{S^2}K\,dA=\frac14\cdot16\pi=4\pi=2\pi\chi(S^2)=2\pi\cdot2.$$
Para uma superfície fechada orientável de gênero $g=1$ (um toro), $\chi=2-2=0$ e a integral da curvatura total deve se anular. Um triângulo geodésico na esfera unitária com três ângulos retos tem excesso angular $\pi/2$ e área $\pi/2$, o que corresponde a $\int K\,dA=\pi/2$.

## Contraexemplo

Seja $S$ uma calota esférica na esfera unitária limitada por um círculo de latitude na colatitude $\theta$. Sua integral de curvatura é $2\pi(1-\cos\theta)$ e sua integral de curvatura geodésica de fronteira é $2\pi\cos\theta$, de modo que a soma é $2\pi$. Se alguém omite o termo de fronteira e aplica $\int K\,dA=2\pi\chi$ a esse disco, conclui falsamente que $2\pi(1-\cos\theta)=2\pi$, o que falha para todo $\theta\ne0$. O termo de fronteira é essencial sempre que $\partial S\ne\varnothing$.

## Erros comuns

Gauss-Bonnet não é apenas um teorema sobre superfícies fechadas; para uma superfície com fronteira, a curvatura geodésica da fronteira deve ser incluída. Além disso, a integral de $K$ em uma superfície fechada orientada é topológica, mas isso não diz que $K$ é constante ou nula; um toro pode ter regiões de curvatura positiva e negativa cuja integral se cancela.

## Conceitos relacionados

Baseia-se na curvatura seccional, no teorema de Green e no grau da aplicação de Gauss. Conduz à classe de Euler e às fórmulas de Gauss-Bonnet-Chern em dimensões superiores.
