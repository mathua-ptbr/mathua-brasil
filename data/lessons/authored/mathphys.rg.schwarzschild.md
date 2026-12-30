# Espaço-tempo de Schwarzschild, horizonte de eventos e teorema de Birkhoff

Apenas semanas depois de Einstein publicar suas equações de campo, Karl Schwarzschild encontrou sua primeira solução exata não trivial de vácuo: o único campo gravitacional com simetria esférica no exterior de qualquer estrela esférica ou buraco negro sem rotação de massa $M$. Características geométricas notáveis emergem imediatamente dessa métrica: um **horizonte de eventos de Schwarzschild** em $r_s = 2GM/c^2$ que é meramente uma singularidade de coordenadas removível nas coordenadas de Kruskal-Szekeres (enquanto $r = 0$ é uma singularidade de curvatura genuína), desvio gravitacional para o vermelho divergindo em $r_s$, uma órbita circular estável mais interna (ISCO) em $r = 3r_s = 6M$ e o **teorema de Birkhoff**, provando que qualquer espaço-tempo de vácuo com simetria esférica é automaticamente estático — portanto, uma estrela esférica pulsando radialmente emite zero ondas gravitacionais!

## Elemento de linha de Schwarzschild, horizonte de eventos e escalar de Kretschmann

Nas coordenadas de Schwarzschild $(t, r, \theta, \phi)$ com assinatura $(-, +, +, +)$ e unidades geométricas $G = c = 1$ (restaurando $r_s = 2GM/c^2$ em unidades do SI), a métrica de vácuo exterior de massa $M > 0$ é
$$ds^2 = -\left(1 - \frac{2M}{r}\right)dt^2 + \left(1 - \frac{2M}{r}\right)^{-1}dr^2 + r^2(d\theta^2 + \sin^2\theta\,d\phi^2).$$
Em $r = r_s = 2M$, $g_{tt} \to 0$ e $g_{rr} \to \infty$, mas o **escalar de curvatura de Kretschmann** invariante por coordenadas $K = R_{\mu\nu\rho\sigma}R^{\mu\nu\rho\sigma} = \frac{48M^2}{r^6}$ permanece completamente finito no horizonte ($K(r_s) = \frac{3}{4M^4}$)! A transformação para coordenadas de Eddington-Finkelstein ou de **Kruskal-Szekeres** mostra que $r = 2M$ é uma hipersuperfície nula suave (o horizonte de eventos) através da qual os cones de luz futuros se inclinam para dentro, aprisionando toda curva causal dentro de $r < 2M$ até atingir a verdadeira singularidade de curvatura $K \to \infty$ em $r = 0$.

## Potencial efetivo, esfera de fótons e ISCO

Como o espaço-tempo de Schwarzschild é estático ($\partial_t$ de Killing) e tem simetria esférica ($\partial_\phi$ de Killing no plano equatorial $\theta = \pi/2$), o movimento geodésico se reduz a uma equação de energia radial unidimensional $\frac{1}{2}\dot{r}^2 + V_{\mathrm{eff}}(r) = \frac{1}{2}E^2$:
- Para **partículas massivas** ($\epsilon = 1$): $V_{\mathrm{eff}}(r) = \frac{1}{2}\left(1 - \frac{2M}{r}\right)\left(1 + \frac{L^2}{r^2}\right) = \frac{1}{2} - \frac{M}{r} + \frac{L^2}{2r^2} - \frac{ML^2}{r^3}$. O termo extra da relatividade geral $-\frac{ML^2}{r^3}$ cria uma barreira instável em $r$ pequeno e elimina órbitas circulares estáveis abaixo do raio da **ISCO** $r_{\mathrm{ISCO}} = 6M = 3r_s$ (com momento angular mínimo $L_{\mathrm{ISCO}} = 2\sqrt{3}M$)!
- Para **fótons** ($\epsilon = 0$): $V_{\mathrm{eff}}(r) = \frac{L^2}{2r^2}\left(1 - \frac{2M}{r}\right)$, com máximo na **esfera de fótons** instável $r_{\mathrm{ph}} = 3M = \frac{3}{2}r_s$!

## Teorema de Birkhoff e desvio gravitacional para o vermelho

O **teorema de Birkhoff** prova que TODA solução $C^2$ com simetria esférica das equações de Einstein de vácuo $R_{\mu\nu} = 0$ (mesmo sem assumir independência do tempo!) é localmente isométrica a um trecho da variedade de Schwarzschild (ou ao espaço de Minkowski plano quando $M = 0$). Para um observador estático mantido no raio $r > r_s$, o tempo próprio passa mais devagar que o tempo coordenado no infinito por $d\tau = \sqrt{1 - r_s/r}\,dt$, dando o **desvio gravitacional para o vermelho** exato $1 + z = \frac{\lambda_{\infty}}{\lambda_{\mathrm{emit}}} = \left(1 - \frac{r_s}{r}\right)^{-1/2}$.

## Definição

O **espaço-tempo de Schwarzschild** de massa $M > 0$ (em unidades geométricas $G = c = 1$) é a solução de vácuo suave maximamente estendida (variedade de Kruskal) contendo a região estática exterior $r > r_s = 2M$ com métrica
$$ds^2 = -\left(1 - \frac{2M}{r}\right)dt^2 + \left(1 - \frac{2M}{r}\right)^{-1}dr^2 + r^2\,d\Omega^2.$$
O **raio de Schwarzschild** é $r_s = 2GM/c^2$, a **esfera de fótons** é $r_{\mathrm{ph}} = 3M$ e a **ISCO** é $r_{\mathrm{ISCO}} = 6M$.

## Teorema

**Teorema de Birkhoff e estabilidade de órbitas circulares.**
1. Qualquer solução $C^2$ com simetria esférica das equações de Einstein de vácuo em 4D $R_{\mu\nu} = 0$ é localmente isométrica ao espaço-tempo de Schwarzschild para alguma constante $M \in \mathbb{R}$ (e, portanto, admite um quarto campo vetorial de Killing $\partial_t$, tipo tempo para $r > 2M$).
2. No espaço-tempo de Schwarzschild exterior ($M > 0$), geodésicas circulares tipo tempo existem para todo $r > 3M$ e são estáveis se e somente se $r \ge 6M$.

## Demonstração

Para (1), escreva a métrica 4D com simetria esférica mais geral em coordenadas de raio areal $(t, r, \theta, \phi)$ (onde $r$ é definido intrinsecamente por $4\pi r^2 = \text{Área}(S^2)$ e $g_{tr}$ é diagonalizado por meio de uma redefinição do tempo):
$$ds^2 = -e^{2\alpha(t, r)}dt^2 + e^{2\beta(t, r)}dr^2 + r^2(d\theta^2 + \sin^2\theta\,d\phi^2).$$
Calcular as componentes de Ricci dá $R_{tr} = \frac{2}{r}\partial_t\beta$. Assim, o vácuo $R_{tr} = 0$ força $\partial_t\beta = 0$, de modo que $\beta = \beta(r)$ é estritamente independente de $t$! Em seguida, a combinação linear $e^{-2\alpha}R_{tt} + e^{-2\beta}R_{rr} = \frac{2}{r}\partial_r(\alpha + \beta) = 0$ força $\alpha(t, r) + \beta(r) = f(t)$. Redefinir a coordenada temporal $d\tilde{t} = e^{f(t)}dt$ absorve $f(t)$ de forma limpa, tornando $\alpha(r) = -\beta(r)$ completamente independente do tempo! Por fim, a equação angular $R_{\theta\theta} = 1 - \frac{d}{dr}(r e^{-2\beta}) = 0$ integra diretamente para $r e^{-2\beta} = r - 2M$ para uma constante $2M$, dando $e^{2\alpha} = e^{-2\beta} = 1 - \frac{2M}{r}$ — a métrica de Schwarzschild estática exata!

Para (2), derive o potencial efetivo massivo $V_{\mathrm{eff}}(r) = \frac{1}{2} - \frac{M}{r} + \frac{L^2}{2r^2} - \frac{ML^2}{r^3}$:
$$V'_{\mathrm{eff}}(r) = \frac{M}{r^2} - \frac{L^2}{r^3} + \frac{3ML^2}{r^4} = 0 \implies L^2 = \frac{Mr^2}{r - 3M},$$
o que exige $r > 3M$ para $L$ real. Substituindo $L^2 = \frac{Mr^2}{r - 3M}$ na segunda derivada, obtém-se
$$V''_{\mathrm{eff}}(r) = -\frac{2M}{r^3} + \frac{3L^2}{r^4} - \frac{12ML^2}{r^5} = \frac{M(r - 6M)}{r^3(r - 3M)}.$$
A estabilidade exige $V''_{\mathrm{eff}}(r) \ge 0$, o que vale se e somente se $r \ge 6M$, estabelecendo $r_{\mathrm{ISCO}} = 6M$.

## Exemplo resolvido

Considere um buraco negro de Schwarzschild com massa geométrica $M = 5\,\text{km}$ (de modo que $r_s = 2M = 10\,\text{km}$).
- Horizonte de eventos: $r_s = 10\,\text{km}$; esfera de fótons: $r_{\mathrm{ph}} = 3M = 15\,\text{km}$; ISCO: $r_{\mathrm{ISCO}} = 6M = 30\,\text{km}$.
- Escalar de Kretschmann no horizonte: $K(r_s) = \frac{48M^2}{(2M)^6} = \frac{3}{4M^4} = \frac{3}{4(625)} = 0,0012\,\text{km}^{-4}$ (completamente finito!).
- Um farol estático pairando em $r = 16\,\text{km}$ emite luz de comprimento de onda $\lambda_{\mathrm{emit}} = 400\,\text{nm}$. Seu fator de desvio gravitacional para o vermelho é
$$1 + z = \left(1 - \frac{10}{16}\right)^{-1/2} = \left(\frac{6}{16}\right)^{-1/2} = \sqrt{\frac{8}{3}} \approx 1,633,$$
Em $r = \frac{25}{16}r_s = 15,625\,\text{km}$, $\sqrt{1 - r_s/r} = \frac{3}{5} = 0,6$, dando o desvio gravitacional para o vermelho exato $z = \frac{5}{3} - 1 = \frac{2}{3}$.

## Contraexemplo

O teorema de Birkhoff exige **vácuo** ($T_{\mu\nu} = 0$, $\Lambda = 0$) e **simetria esférica**; além disso, na região interior $r < 2M$, o campo vetorial de Killing $\partial_t$ torna-se **tipo espaço** ($g_{tt} > 0$), de modo que o espaço-tempo dentro do horizonte é **dinâmico (não estático!)** embora seja isométrico à métrica de Schwarzschild! Se abandonarmos a simetria esférica (digamos, uma massa quadrupolar pulsante com simetria axial), a métrica de vácuo exterior NÃO é independente do tempo e irradia ondas gravitacionais. Se adicionarmos uma constante cosmológica não nula $\Lambda \neq 0$, a única solução com simetria esférica passa a ser a métrica de Schwarzschild-de Sitter $f(r) = 1 - \frac{2M}{r} - \frac{\Lambda}{3}r^2$.

### Erro comum

Os estudantes frequentemente interpretam a explosão de $g_{rr} = (1 - 2M/r)^{-1}$ em $r = 2M$ como uma singularidade física onde as forças de maré se tornam infinitas, ou afirmam que um observador em queda leva tempo *próprio* infinito para atingir o horizonte. Na verdade, $K(2M) = \frac{3}{4M^4}$ é finito (mesmo minúsculo para buracos negros supermassivos!); um observador em queda livre cruza $r = 2M$ em **tempo próprio finito** (apenas o tempo coordenado de Schwarzschild $t$ do observador distante diverge!).

## Conceitos relacionados

Esta aula se baseia em Conservação do tensor de energia-momento e equações de campo de Einstein. Ela fornece a base para Métrica de Kerr rotativa, ergosfera e arrasto de referenciais.
