# Método das imagens em eletrostática

Quando uma carga puntiforme se aproxima de uma superfície metálica aterrada, os elétrons livres no condutor se redistribuem para manter toda a superfície em potencial zero. Calcular o campo elétrico resultante diretamente a partir da densidade de carga superficial induzida desconhecida é difícil, mas o primeiro teorema de unicidade fornece um atalho notavelmente elegante. Se removermos o condutor e colocarmos um pequeno conjunto de cargas imagem fictícias fora da região física de interesse, de modo que a fronteira permaneça uma equipotencial em $V = 0$, o potencial resultante dentro da região física é garantidamente exato. A construção por imagens funciona apenas para fronteiras altamente simétricas, como planos, cunhas e esferas.

## Força de atração entre uma carga puntiforme e um plano aterrado

Coloque uma carga puntiforme $q$ a uma distância perpendicular $d > 0$ acima de um plano condutor infinito aterrado em $z = 0$. Colocar uma única carga imagem $q' = -q$ em $z = -d$ faz com que $V(x, y, 0) = 0$ identicamente. Para $z > 0$, a carga real experimenta exatamente o mesmo campo elétrico como se $q'$ estivesse presente à distância $2d$, produzindo uma força atrativa em direção ao plano de módulo
$$F = \frac{1}{4\pi\varepsilon_0}\frac{q^2}{(2d)^2} = \frac{k_e q^2}{4d^2}.$$
A força é sempre atrativa, independentemente do sinal de $q$.

## Densidade de carga superficial induzida em um plano condutor aterrado

Usando $E_z(x, y, 0^+) = -\partial V/\partial z|_{z=0^+}$ e a relação de fronteira do condutor $\sigma = \varepsilon_0 E_z(x, y, 0^+)$, a densidade de carga superficial induzida à distância radial $r = \sqrt{x^2 + y^2}$ do pé da perpendicular é
$$\sigma(r) = -\frac{q d}{2\pi (r^2 + d^2)^{3/2}}.$$
Ela atinge o máximo diretamente sob a carga em $r = 0$, com $\sigma(0) = -q/(2\pi d^2)$, e a integração de $\sigma(r)$ sobre todo o plano recupera a carga induzida total $Q_{\text{ind}} = -q$.

## Carga imagem e posição para uma esfera condutora aterrada

Para uma carga puntiforme $q$ localizada à distância $a > R$ do centro de uma esfera condutora aterrada de raio $R$, uma única carga imagem colocada dentro da esfera ao longo da reta que une o centro e $q$ impõe $V = 0$ sobre toda a superfície esférica:
$$q' = -\frac{R}{a}\,q, \qquad b = \frac{R^2}{a}.$$
Como $a > R$, a imagem sempre se encontra estritamente dentro da esfera ($b < R$), fora da região física $r > R$.

## Definição

No método das imagens, um domínio físico $\Omega$ com densidade de carga especificada $\rho$ e condição de contorno de Dirichlet $V|_{\partial\Omega} = V_0$ é resolvido introduzindo cargas imagem auxiliares estritamente fora de $\Omega$ (em $\mathbb{R}^3 \setminus \Omega$). As coordenadas para o plano aterrado colocam o condutor em $z = 0$ e o semiespaço físico em $z > 0$, com normal exterior $+\hat{\mathbf{z}}$. A carga imagem $q'$ tem unidade SI $\text{C}$, a posição da imagem $b$ tem unidade $\text{m}$, a força $F$ tem unidade $\text{N}$ e a densidade de carga superficial induzida $\sigma$ tem unidade $\text{C/m}^2$.

## Dedução

Para uma carga $q$ em $(0, 0, d)$ acima do plano $z = 0$, combine seu potencial com uma imagem $q' = -q$ em $(0, 0, -d)$:
$$V(x, y, z) = \frac{q}{4\pi\varepsilon_0}\left(\frac{1}{\sqrt{x^2 + y^2 + (z - d)^2}} - \frac{1}{\sqrt{x^2 + y^2 + (z + d)^2}}\right).$$
No semiespaço físico $z > 0$, $V$ satisfaz a equação de Poisson com a única fonte física $q$ em $(0, 0, d)$ (a imagem está em $z = -d < 0$). Em $z = 0$, as duas raízes quadradas são idênticas, de modo que $V(x, y, 0) = 0$; além disso, $V \to 0$ quando $r \to \infty$. Pelo primeiro teorema de unicidade, $V$ é a solução exata para $z \ge 0$. Derivando em relação a $z$ em $z = 0^+$, obtém-se
$$\sigma(r) = -\varepsilon_0 \left.\frac{\partial V}{\partial z}\right|_{z=0^+} = -\frac{q}{4\pi}\left(\frac{d}{(r^2 + d^2)^{3/2}} + \frac{d}{(r^2 + d^2)^{3/2}}\right) = -\frac{qd}{2\pi(r^2 + d^2)^{3/2}}.$$

## Exemplo resolvido

Uma carga puntiforme $q = +6.0\,\mu\text{C}$ é colocada à distância $a = 0.50\text{ m}$ do centro de uma esfera condutora aterrada de raio $R = 0.20\text{ m}$. Encontre a carga imagem $q'$, sua distância $b$ ao centro da esfera e o módulo da força que puxa $q$ em direção à esfera ($k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$).

1. Carga imagem: $q' = -(R/a)q = -(0.20/0.50)(6.0\,\mu\text{C}) = -2.4\,\mu\text{C}$.
2. Posição da imagem: $b = R^2/a = (0.20)^2 / 0.50 = 0.04 / 0.50 = 0.08\text{ m}$ a partir do centro.
3. Separação entre $q$ e $q'$: $a - b = 0.50 - 0.08 = 0.42\text{ m}$.
4. Módulo da força atrativa:
$$F = k_e \frac{|q q'|}{(a - b)^2} = (9 \times 10^9)\frac{(6.0 \times 10^{-6})(2.4 \times 10^{-6})}{(0.42)^2} = \frac{0.1296}{0.1764} \approx 0.735\text{ N}.$$
Verificação de unidades: $(\text{N}\cdot\text{m}^2/\text{C}^2)\cdot\text{C}^2/\text{m}^2 = \text{N}$.

## Casos limites e validade

- **Limite de plano de uma esfera ($R \to \infty$ com $d = a - R$ fixo):** Quando $R \to \infty$, $q' = -q R/(R + d) \to -q$ e $a - b = a - R^2/a = (a^2 - R^2)/a \to 2d$, recuperando o resultado do plano aterrado.
- **Fronteira de validade sem interior:** O potencial da imagem é estritamente FALSO dentro do condutor ($z < 0$ ou $r < R$), onde o potencial real é identicamente nulo e o campo elétrico real se anula.
- **Fator de um meio no trabalho:** A energia potencial de $q$ acima de um plano aterrado é $U = -k_e q^2/(4d)$, metade da energia do par de duas cargas reais, porque os campos existem apenas no semiespaço $z > 0$.

### Erro comum

Calcular a energia eletrostática de uma carga acima de um plano aterrado como $-k_e q^2/(2d)$ em vez de $-k_e q^2/(4d)$, tratando a imagem como uma carga real cuja própria energia de campo reside no semiespaço $z < 0$, ou aplicar a fórmula da imagem dentro do metal, onde $V$ é na verdade constante.

## Conceitos relacionados

Esta aula se baseia em Teoremas de unicidade para potenciais eletrostáticos e no Método das imagens. Ela fornece uma técnica analítica central para problemas de valor de contorno em eletrostática e no projeto de capacitores.
