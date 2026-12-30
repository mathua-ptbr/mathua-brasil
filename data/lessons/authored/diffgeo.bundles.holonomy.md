# Holonomia de conexões

A holonomia registra a transformação linear produzida pelo transporte paralelo ao longo de laços fechados. Sua álgebra de Lie é gerada por transportes de curvatura, dando uma ligação concreta entre a curvatura e a geometria global.

## Definição

Seja $(E,\nabla)$ um fibrado vetorial com conexão sobre uma variedade conexa $M$ e fixe um ponto base $p\in M$. Para um laço suave por partes $\gamma$ com base em $p$, o transporte paralelo dá uma aplicação linear invertível $P_\gamma:E_p\to E_p$. O grupo de holonomia em $p$ é
$$\operatorname{Hol}_p(\nabla)=\{P_\gamma:\gamma\text{ é um laço com base em }p\},$$
um subgrupo de $\mathrm{GL}(E_p)$. O grupo de holonomia restrita usa apenas laços homotópicos a um ponto em $M$. Para um fibrado principal $G$, o grupo de holonomia em um ponto da fibra é calculado por levantamentos horizontais em $P$ e está contido em $G$ a menos de conjugação quando o ponto base muda. Para a conexão de Levi-Civita de uma métrica riemanniana, a holonomia está contida em $\mathrm{O}(T_pM)$.

## Teorema e demonstração

**Teorema.** O grupo de holonomia é um subgrupo de Lie do grupo de estrutura, e o grupo de holonomia restrita é trivial se e somente se a curvatura se anula identicamente. Teorema de Ambrose-Singer: a álgebra de Lie do grupo de holonomia restrita é gerada pelos valores obtidos ao transportar paralelamente os tensores de curvatura $R(X,Y)$ ao longo de caminhos de volta ao ponto base. Para uma conexão genérica em um fibrado vetorial real de posto $r$, o grupo de holonomia completo é $\mathrm{GL}(r,\mathbb R)$ de dimensão $r^2$. Em uma variedade riemanniana, a holonomia de Levi-Civita está contida em $\mathrm{O}(n)$, com dimensão no máximo $n(n-1)/2$.

**Esboço da demonstração.** Concatenar laços corresponde a multiplicar as aplicações de transporte paralelo, e inverter um laço dá o transporte inverso, logo a holonomia é um subgrupo. A dependência suave do transporte paralelo em relação aos parâmetros do laço dá uma estrutura de subgrupo de Lie por meio do teorema do subgrupo fechado em uma representação de dimensão finita adequada. Se a curvatura é nula, a distribuição horizontal é integrável e o transporte paralelo ao longo de um laço pequeno é a identidade; contrair um laço homotópico a um ponto por uma homotopia e subdividi-lo em laços pequenos mostra que a holonomia restrita é trivial. Reciprocamente, uma componente de curvatura não nula produz holonomia não nula ao longo de um laço suficientemente pequeno, e a construção de Ambrose-Singer transporta paralelamente transportes infinitesimais de curvatura ao longo de um conjunto denso de caminhos para gerar a álgebra de Lie de holonomia. Para uma conexão genérica, as matrizes de transição e os operadores de curvatura geram todas as unidades matriciais, dando todo o $\mathrm{gl}(r,\mathbb R)$.

## Exemplo resolvido

Em um cone formado a partir de um setor circular de ângulo total $2\pi m/n$ com $m=2$ e $n=3$, o ângulo total é $4\pi/3$ e o déficit angular é $2\pi-4\pi/3=2\pi/3$. O transporte paralelo ao redor do vértice gira um vetor da fibra pelo ângulo de déficit. Medido em unidades de $2\pi/n=2\pi/3$, o ângulo de holonomia é 1, e a fórmula $n-m=3-2=1$ dá o mesmo valor. Na esfera unitária, um triângulo geodésico com ângulos $90^\circ$, $90^\circ$, $90^\circ$ tem rotação de holonomia $90^\circ$.

## Contraexemplo

Em um plano, a conexão de Levi-Civita tem holonomia trivial em torno de todo laço. Em um toro plano, a conexão de Levi-Civita também tem holonomia trivial porque as coordenadas padrão dão um referencial paralelo global, ainda que o toro tenha grupo fundamental não trivial. No entanto, uma conexão plana com potencial de gauge constante $A=a\,dt$ ao redor do círculo tem holonomia $e^{-2\pi a}\ne1$; a planaridade só anula a holonomia restrita (laços homotópicos a um ponto), não a holonomia em torno de laços não contrátil.

## Erros comuns

Curvatura nula não implica holonomia trivial em torno de todo laço em uma variedade que não é simplesmente conexa; implica holonomia restrita trivial. Além disso, a holonomia de uma conexão não é o mesmo que a curvatura em um ponto: a curvatura gera a álgebra de Lie de holonomia somente após transporte paralelo e integração, e a holonomia global pode ser maior que o grupo gerado pela curvatura local se a base não for simplesmente conexa.

## Conceitos relacionados

Baseia-se em transporte paralelo e formas de curvatura. Conduz a Ambrose-Singer, à classificação de Berger e a problemas de moduli da teoria de gauge.
