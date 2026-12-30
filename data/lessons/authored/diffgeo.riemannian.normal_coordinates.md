# Coordenadas normais e lema de Gauss

As coordenadas normais identificam uma vizinhança de um ponto com uma bola no espaço tangente por meio da aplicação exponencial. Elas tornam a métrica euclidiana na origem e anulam as derivadas primeiras da métrica nesse ponto.

## Definição

Escolha uma base ortonormal $e_1,\dots,e_n$ de $T_pM$ e defina as coordenadas normais por
$$\varphi(x^1,\dots,x^n)=\exp_p\left(\sum_{i=1}^n x^i e_i\right).$$
Nessas coordenadas $x(p)=0$, $g_{ij}(0)=\delta_{ij}$ e as linhas coordenadas que passam por 0 são geodésicas. Equivalentemente, $\partial_kg_{ij}(0)=0$ para todos $i,j,k$, de modo que todos os símbolos de Christoffel se anulam na origem. As coordenadas são válidas em uma bola de raio menor que o raio de injetividade em $p$.

## Teorema e demonstração

**Teorema.** Em coordenadas normais em $p$, $g_{ij}(0)=\delta_{ij}$ e $\partial_kg_{ij}(0)=0$. O lema de Gauss diz que, para $v\in T_pM$ e $w\in T_pM$, o campo vetorial radial $\partial_r$ ao longo da geodésica $t\mapsto\exp_p(tv)$ é ortogonal às esferas geodésicas, de modo que $g(\partial_r,w)=g(v,w)$ após identificação por transporte paralelo. A expansão de segunda ordem é
$$g_{ij}(x)=\delta_{ij}-\frac13\sum_{k,l}R_{ikjl}(0)x^kx^l+O(|x|^3).$$

**Esboço da demonstração.** A identidade $g_{ij}(0)=\delta_{ij}$ decorre do fato de a derivada de $\exp_p$ em 0 ser a identidade na base ortonormal escolhida. O anulamento das derivadas primeiras decorre de os símbolos de Christoffel se anularem em coordenadas normais na origem, e de $\Gamma^k_{ij}=\frac12g^{kl}(\partial_ig_{jl}+\partial_jg_{il}-\partial_lg_{ij})$ mais a simetria implicarem que essas derivadas se anulam. O lema de Gauss é demonstrado considerando a variação de uma geodésica radial e derivando o quadrado da distância; o campo de variação é um campo de Jacobi, e seu produto interno radial é constante, com valor $g(v,w)$ em 0. Expandindo a métrica em coordenadas normais e usando as simetrias do tensor de curvatura, obtém-se o termo de segunda ordem.

## Exemplo resolvido

Em coordenadas normais na origem, o quadrado da distância geodésica de um ponto de coordenadas $(3,4)$ é $3^2+4^2=25$, logo sua distância à origem é 5. Em uma esfera redonda de raio 1, os círculos geodésicos satisfazem $C(r)=2\pi\sin r=2\pi r-\frac{\pi}{3}r^3+\cdots$, mostrando a correção cúbica de curvatura nas coordenadas normais.

## Contraexemplo

Considere coordenadas polares em $\mathbb R^2$ no ponto $(r,\theta)=(1,0)$. A métrica nesse ponto é $\operatorname{diag}(1,1)$ quando avaliada ali, mas $\partial_rg_{\theta\theta}=2r=2\ne0$. Assim, a métrica é igual à identidade no ponto sem que essas coordenadas sejam coordenadas normais; as derivadas primeiras também precisam se anular.

## Erros comuns

As coordenadas normais não tornam a métrica euclidiana em toda uma vizinhança; elas apenas fazem $g=\delta$ na origem e anulam suas derivadas primeiras ali. A curvatura aparece no termo de segunda ordem. Além disso, as coordenadas normais geralmente são apenas locais e não podem ser usadas além do lugar de corte.

## Conceitos relacionados

Baseia-se na aplicação exponencial e nas métricas riemannianas. É usada em campos de Jacobi, expansões de curvatura e no teorema de Hopf-Rinow.
