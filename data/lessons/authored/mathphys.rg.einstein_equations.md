# Conservação do tensor de energia-momento e equações de campo de Einstein

Como a matéria dita a curvatura do espaço-tempo? Na gravitação newtoniana, a equação de Poisson $\nabla^2\Phi = 4\pi G\rho$ relaciona a segunda derivada do potencial à densidade de massa. Na relatividade geral, a fonte da gravidade é o **tensor de energia-momento** simétrico $T_{\mu\nu}$, que obedece à conservação covariante local $\nabla^\mu T_{\mu\nu} = 0$. Como o tensor de Ricci $R_{\mu\nu}$ NÃO é automaticamente livre de divergência, Einstein combinou $R_{\mu\nu}$ com o escalar de Ricci $R$ no único tensor geométrico livre de divergência — o **tensor de Einstein** $G_{\mu\nu} = R_{\mu\nu} - \frac{1}{2}R g_{\mu\nu}$ — produzindo as equações de campo $G_{\mu\nu} + \Lambda g_{\mu\nu} = 8\pi G T_{\mu\nu}$ (com $c = 1$), dedutíveis diretamente da ação de Einstein-Hilbert!

## Tensor de energia-momento e conservação local nabla^mu T_{mu nu} = 0

Na assinatura lorentziana $(-, +, +, +)$ com $c = 1$, o tensor de energia-momento simétrico $T_{\mu\nu} = T_{\nu\mu}$ mede o fluxo do $\mu$-momento através de uma superfície de $x^\nu$ constante. Para um **fluido perfeito** com densidade de energia no referencial de repouso $\rho$, pressão isotrópica $p$ e quadrivetor velocidade $u^\mu$ ($u_\mu u^\mu = -1$),
$$T_{\mu\nu} = (\rho + p)u_\mu u_\nu + p g_{\mu\nu}, \qquad T = g^{\mu\nu}T_{\mu\nu} = -\rho + 3p.$$
Observe que para radiação/eletromagnetismo ($p = \rho/3$), o traço $T = -\rho + 3(\rho/3) = 0$ se anula identicamente! A conservação local de energia e momento assume a forma covariante $\nabla^\mu T_{\mu\nu} = 0$, que se reduz às equações de Euler relativísticas e à equação da continuidade no espaço-tempo curvo.

## Identidade de Bianchi contraída e o tensor de Einstein

Por que Einstein NÃO pôde escrever $R_{\mu\nu} = 8\pi G T_{\mu\nu}$? Porque a **segunda identidade de Bianchi contraída** prova que $\nabla^\mu R_{\mu\nu} = \frac{1}{2}\nabla_\nu R$, de modo que $R_{\mu\nu}$ não é livre de divergência a menos que $R$ seja constante! Subtrair $\frac{1}{2}R g_{\mu\nu}$ cancela o gradiente exatamente: $G_{\mu\nu} = R_{\mu\nu} - \frac{1}{2}R g_{\mu\nu}$ satisfaz $\nabla^\mu G_{\mu\nu} = 0$ **identicamente** em toda variedade pseudo-riemanniana! Tomando o traço da equação de Einstein $G_{\mu\nu} + \Lambda g_{\mu\nu} = \kappa T_{\mu\nu}$ ($\kappa = 8\pi G/c^4$) em $n$ dimensões do espaço-tempo, obtém-se $(1 - \frac{n}{2})R + n\Lambda = \kappa T$; em $n = 4$ dimensões, isso fornece a forma com traço invertido $R = 4\Lambda - \kappa T$ e $R_{\mu\nu} = \Lambda g_{\mu\nu} + \kappa\bigl(T_{\mu\nu} - \frac{1}{2}T g_{\mu\nu}\bigr)$!

## Ação de Einstein-Hilbert e unicidade de Lovelock

Variar a **ação de Einstein-Hilbert** $S_{\mathrm{EH}}[g] = \frac{1}{16\pi G}\int_M (R - 2\Lambda)\sqrt{-g}\,d^4 x + S_{\mathrm{matter}}[g, \psi]$ em relação à métrica inversa $g^{\mu\nu}$ fornece $\delta S_{\mathrm{EH}} = \frac{1}{16\pi G}\int (G_{\mu\nu} + \Lambda g_{\mu\nu} - 8\pi G T_{\mu\nu})\delta g^{\mu\nu}\sqrt{-g}\,d^4 x$ (onde $T_{\mu\nu} = -\frac{2}{\sqrt{-g}}\frac{\delta S_{\mathrm{matter}}}{\delta g^{\mu\nu}}$); a invariância de $S_{\mathrm{matter}}$ por difeomorfismos implica automaticamente $\nabla^\mu T_{\mu\nu} = 0$! Em $n = 4$ dimensões, o teorema de Lovelock garante que $G_{\mu\nu} + \Lambda g_{\mu\nu}$ é o **único** tensor simétrico livre de divergência construído a partir de $g_{\mu\nu}$ e de suas duas primeiras derivadas.

## Definição

Em uma variedade lorentziana $n$-dimensional $(M, g)$ ($n \ge 3$) com assinatura $(-, +, \dots, +)$, tensor de Ricci $R_{\mu\nu} = R^\alpha{}_{\mu\alpha\nu}$ e curvatura escalar $R = g^{\mu\nu}R_{\mu\nu}$, o **tensor de Einstein** é $G_{\mu\nu} = R_{\mu\nu} - \frac{1}{2}R g_{\mu\nu}$. Em $n = 4$ dimensões (com $c = 1$), as **equações de campo de Einstein** com constante cosmológica $\Lambda$ e tensor de energia-momento $T_{\mu\nu}$ são
$$G_{\mu\nu} + \Lambda g_{\mu\nu} = 8\pi G\,T_{\mu\nu}.$$

## Teorema

**Identidade de Bianchi contraída e equações de Einstein com traço invertido.** Seja $(M, g)$ uma variedade lorentziana suave $n$-dimensional ($n \ge 3$).
1. $\nabla^\mu G_{\mu\nu} = 0$ identicamente; portanto $G_{\mu\nu} + \Lambda g_{\mu\nu} = \kappa T_{\mu\nu}$ implica a conservação local do tensor de energia-momento $\nabla^\mu T_{\mu\nu} = 0$.
2. Em $n$ dimensões, $G_{\mu\nu} + \Lambda g_{\mu\nu} = \kappa T_{\mu\nu}$ é algebricamente equivalente a
$$R_{\mu\nu} = \frac{2\Lambda}{n - 2}g_{\mu\nu} + \kappa\left(T_{\mu\nu} - \frac{1}{n - 2}T g_{\mu\nu}\right), \qquad R = \frac{2n\Lambda - 2\kappa T}{n - 2}.$$

## Demonstração

Para (1), comece pela segunda identidade de Bianchi para o tensor de Riemann:
$$\nabla_\lambda R_{\rho\sigma\mu\nu} + \nabla_\mu R_{\rho\sigma\nu\lambda} + \nabla_\nu R_{\rho\sigma\lambda\mu} = 0.$$
Contraia com $g^{\rho\mu}$ usando a compatibilidade com a métrica ($\nabla g = 0$) e a antissimetria $R_{\rho\sigma\nu\lambda} = -R_{\rho\sigma\lambda\nu}$:
$$\nabla_\lambda R_{\sigma\nu} - \nabla_\nu R_{\sigma\lambda} + \nabla^\rho R_{\rho\sigma\nu\lambda} = 0.$$
Agora contraia com $g^{\sigma\nu}$: o primeiro termo dá $\nabla_\lambda R$, o segundo dá $-\nabla^\nu R_{\nu\lambda}$ e o terceiro dá $\nabla^\rho(-R_{\rho\lambda}) = -\nabla^\rho R_{\rho\lambda}$ (usando $R_{\rho\sigma\nu\lambda}g^{\sigma\nu} = -R_{\rho\sigma\lambda\nu}g^{\sigma\nu} = -R_{\rho\lambda}$). Combinando os três termos, obtém-se
$$\nabla_\lambda R - 2\nabla^\mu R_{\mu\lambda} = 0 \implies \nabla^\mu\!\left(R_{\mu\lambda} - \frac{1}{2}R g_{\mu\lambda}\right) = \nabla^\mu G_{\mu\lambda} = 0.$$
Como $\nabla^\mu(\Lambda g_{\mu\nu}) = 0$, tomar $\nabla^\mu$ de $G_{\mu\nu} + \Lambda g_{\mu\nu} = \kappa T_{\mu\nu}$ força imediatamente $\nabla^\mu T_{\mu\nu} = 0$.

Para (2), contraia $R_{\mu\nu} - \frac{1}{2}R g_{\mu\nu} + \Lambda g_{\mu\nu} = \kappa T_{\mu\nu}$ com $g^{\mu\nu}$ usando $g^{\mu\nu}g_{\mu\nu} = n$:
$$R - \frac{n}{2}R + n\Lambda = \kappa T \implies \left(1 - \frac{n}{2}\right)R = \kappa T - n\Lambda \implies R = \frac{2n\Lambda - 2\kappa T}{n - 2}.$$
Substituindo essa expressão de $R$ de volta em $R_{\mu\nu} = \frac{1}{2}R g_{\mu\nu} - \Lambda g_{\mu\nu} + \kappa T_{\mu\nu}$, obtém-se
$$R_{\mu\nu} = \frac{n\Lambda - \kappa T - (n-2)\Lambda}{n - 2}g_{\mu\nu} + \kappa T_{\mu\nu} = \frac{2\Lambda}{n - 2}g_{\mu\nu} + \kappa\left(T_{\mu\nu} - \frac{1}{n - 2}T g_{\mu\nu}\right).$$

## Exemplo resolvido

Considere um fluido perfeito cosmológico 4-dimensional ($c = 1$, $8\pi G = 1$, $\Lambda = 0$) com densidade de energia $\rho = 12$ e pressão $p = 2$ (equação de estado $p = w\rho$ com $w = 1/6$). Calcule o traço do tensor de energia-momento $T$, o escalar de Ricci $R$ e a componente no referencial de repouso $R_{00}$ (onde $u^\mu = (1, 0, 0, 0)$ e $g_{00} = -1$):
- $T = -\rho + 3p = -12 + 6 = -6$.
- Em $n = 4$ com $\Lambda = 0$ e $\kappa = 1$, $R = -T = +6$.
- Como $T_{00} = (\rho + p)(-1)^2 + p(-1) = \rho = 12$, a equação com traço invertido fornece
$$R_{00} = T_{00} - \frac{1}{2}T g_{00} = 12 - \frac{1}{2}(-6)(-1) = 12 - 3 = 9 = \frac{1}{2}(\rho + 3p).$$
Observe que a pressão contribui com $3p$ ao lado de $\rho$ como fonte ativa de atração gravitacional ($R_{00} = 4\pi G(\rho + 3p)$ em unidades completas)!

## Contraexemplo

A hipótese de dimensão **$n \ge 3$** no Teorema (2) é estritamente necessária! Em $n = 2$ dimensões do espaço-tempo, o tensor de Riemann tem apenas UMA componente independente, de modo que $R_{\mu\nu} = \frac{1}{2}R g_{\mu\nu}$ identicamente em TODA variedade lorentziana 2D! Consequentemente, o tensor de Einstein se anula identicamente ($G_{\mu\nu} \equiv 0$): $2 - 2 = 0$ divide por zero em $R = \frac{2n\Lambda - 2\kappa T}{n-2}$, a ação de Einstein-Hilbert $\int R\sqrt{-g}\,d^2x = 4\pi\chi(M)$ é puramente topológica (teorema de Gauss-Bonnet) e a gravitação de Einstein padrão NÃO tem dinâmica propagante em $n = 2$! Mesmo em $n = 3$, o tensor de Weyl se anula identicamente, de modo que o vácuo ($T_{\mu\nu} = 0, \Lambda = 0$) força um espaço-tempo completamente plano, sem ondas gravitacionais; $n = 4$ é a menor dimensão que admite radiação gravitacional no vácuo!

### Erro comum

Os estudantes frequentemente supõem que o vácuo ($T_{\mu\nu} = 0, \Lambda = 0$) implica espaço-tempo plano ($R^\mu{}_{\nu\rho\sigma} = 0$). Em $n = 4$ dimensões, $T_{\mu\nu} = 0$ força APENAS o tensor de Ricci a se anular ($R_{\mu\nu} = 0$, 10 equações), deixando as 10 componentes independentes do **tensor de curvatura de Weyl** $C_{\mu\nu\rho\sigma}$, que tem traço nulo, completamente livres — as quais carregam o campo de maré de um buraco negro de Schwarzschild e as ondas gravitacionais em propagação!

## Conceitos relacionados

Esta aula se baseia em Geodésicas do espaço-tempo, tempo próprio e desvio geodésico, identidades de Bianchi e curvatura de Ricci. Ela fornece a base para o espaço-tempo de Schwarzschild, horizonte de eventos e teorema de Birkhoff e a equação de Raychaudhuri, condições de energia e singularidades.
