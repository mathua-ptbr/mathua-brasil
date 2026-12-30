# Equação de Raychaudhuri, condições de energia e singularidades

Durante décadas após a descoberta de Schwarzschild, os físicos se perguntavam se a singularidade central em $r = 0$ era apenas um artefato da simetria esférica perfeita que desapareceria em qualquer colapso assimétrico realista. Em 1965, Roger Penrose e, mais tarde, Stephen Hawking destruíram essa esperança com os **teoremas de singularidade**: usando apenas a **equação de Raychaudhuri** (que acompanha como feixes de geodésicas se focalizam sob curvatura), um requisito razoável de positividade sobre a matéria (**condições de energia**) e uma condição de aprisionamento (como uma superfície aprisionada ou um universo em expansão), eles provaram que a **incompletude geodésica** é uma característica inevitável e genérica da relatividade geral, independentemente da simetria!

## Congruências geodésicas e a equação de Raychaudhuri

Considere uma congruência suave de geodésicas temporais parametrizadas afimmente com vetor tangente unitário $u^\mu$ ($u_\mu u^\mu = -1$, $\nabla_u u = 0$). Decomponha o tensor gradiente de velocidade espacial $B_{\mu\nu} = \nabla_\nu u_\mu$ (ortogonal a $u^\mu$) em três partes irredutíveis no subespaço ortogonal tridimensional $h_{\mu\nu} = g_{\mu\nu} + u_\mu u_\nu$:
$$B_{\mu\nu} = \frac{1}{3}\theta\,h_{\mu\nu} + \sigma_{\mu\nu} + \omega_{\mu\nu},$$
onde a **expansão** $\theta = \nabla_\mu u^\mu$ mede o crescimento fracionário do volume, o **cisalhamento** $\sigma_{\mu\nu} = B_{(\mu\nu)} - \frac{1}{3}\theta h_{\mu\nu}$ mede a distorção que preserva volume ($\sigma_{\mu\nu}\sigma^{\mu\nu} \ge 0$) e a **vorticidade** $\omega_{\mu\nu} = B_{[\mu\nu]}$ mede a torção ($\omega_{\mu\nu}\omega^{\mu\nu} \ge 0$). Derivando $\theta$ ao longo do tempo próprio $\tau$, obtém-se a **equação de Raychaudhuri temporal**:
$$\frac{d\theta}{d\tau} = -\frac{1}{3}\theta^2 - \sigma_{\mu\nu}\sigma^{\mu\nu} + \omega_{\mu\nu}\omega^{\mu\nu} - R_{\mu\nu}u^\mu u^\nu.$$
(Para uma congruência de geodésicas nulas em 4D com parâmetro afim $\lambda$, o coeficiente $1/3$ muda para $1/2$ porque o espaço de tela transversal é bidimensional!)

## Condições de energia e focalização gravitacional

Para concluir que a gravidade é universalmente **atrativa** ($R_{\mu\nu}u^\mu u^\nu \ge 0$), a física impõe **condições de energia** locais pontuais sobre $T_{\mu\nu}$ (que, via equações de Einstein, se traduzem diretamente em positividade do Ricci):
- **Condição de Energia Nula (NEC)**: $T_{\mu\nu}k^\mu k^\nu \ge 0$ para todo $k^\mu$ nulo (para um fluido perfeito: $\rho + p \ge 0$), equivalente a $R_{\mu\nu}k^\mu k^\nu \ge 0$ (mesmo com $\Lambda \neq 0$!).
- **Condição de Energia Fraca (WEC)**: $T_{\mu\nu}u^\mu u^\nu \ge 0$ para todo $u^\mu$ temporal ($\rho \ge 0$ e $\rho + p \ge 0$).
- **Condição de Energia Forte (SEC)**: $(T_{\mu\nu} - \frac{1}{2}T g_{\mu\nu})u^\mu u^\nu \ge 0$ ($\rho + p \ge 0$ e $\rho + 3p \ge 0$), equivalente, para $\Lambda = 0$, à condição de convergência temporal $R_{\mu\nu}u^\mu u^\nu \ge 0$!
- **Condição de Energia Dominante (DEC)**: WEC mais $-T^\mu{}_\nu u^\nu$ é causal futuro-direcionado ($\rho \ge |p|$).

## Tempo de explosão da cáustica e os teoremas de Penrose-Hawking

Sempre que uma congruência temporal é ortogonal a hipersuperfícies (irrotacional, $\omega_{\mu\nu} = 0$) e a SEC vale ($R_{\mu\nu}u^\mu u^\nu \ge 0$), a equação de Raychaudhuri se simplifica para a desigualdade de Riccati $\frac{d\theta}{d\tau} \le -\frac{1}{3}\theta^2$. Se o feixe é inicialmente convergente ($\theta(0) = \theta_0 < 0$), a integração imediatamente força $\theta(\tau) \to -\infty$ (uma **cáustica / ponto conjugado**) dentro de um tempo próprio finito $\tau \le \frac{3}{|\theta_0|}$ (ou parâmetro afim $\lambda \le \frac{2}{|\theta_0|}$ para congruências nulas)! Combinando a focalização com a hiperbolicidade global e uma **superfície aprisionada fechada** (onde AMBAS as congruências nulas, de saída e de entrada, têm $\theta_0 < 0$), obtém-se o teorema de Penrose: o espaço-tempo DEVE ser nulo-geodesicamente incompleto!

## Definição

Para uma congruência de geodésicas temporais ortogonal a hipersuperfícies ($u_\mu u^\mu = -1$, $\omega_{\mu\nu} = 0$) em um espaço-tempo 4D com expansão $\theta = \nabla_\mu u^\mu$ e cisalhamento $\sigma_{\mu\nu}$, a **condição de convergência temporal** é $R_{\mu\nu}u^\mu u^\nu \ge 0$ (equivalente à **Condição de Energia Forte** $\rho + 3p \ge 0$, $\rho + p \ge 0$ quando $\Lambda = 0$). Para uma congruência de geodésicas nulas ($k_\mu k^\mu = 0$, $\omega_{\mu\nu} = 0$), a **condição de convergência nula** é $R_{\mu\nu}k^\mu k^\nu \ge 0$ (equivalente à **Condição de Energia Nula** $\rho + p \ge 0$).

## Teorema

**Teorema da Focalização (Cota de Raychaudhuri).** Seja $u^\mu$ uma congruência de geodésicas temporais ortogonal a hipersuperfícies ($\omega_{\mu\nu} = 0$) em um espaço-tempo 4D satisfazendo a condição de convergência temporal $R_{\mu\nu}u^\mu u^\nu \ge 0$. Se $\theta(0) = \theta_0 < 0$ ao longo de uma geodésica $\gamma(\tau)$, então $\theta(\tau) \to -\infty$ dentro do tempo próprio
$$\tau_* \le \frac{3}{|\theta_0|}$$
(supondo que a geodésica se estenda até lá). Para uma congruência nula ortogonal a hipersuperfícies satisfazendo $R_{\mu\nu}k^\mu k^\nu \ge 0$ com $\theta(0) = \theta_0 < 0$, a focalização ocorre dentro do parâmetro afim $\lambda_* \le \frac{2}{|\theta_0|}$.

## Demonstração

Primeiro, deduza a equação de Raychaudhuri a partir da identidade de Ricci $(\nabla_\nu \nabla_\mu - \nabla_\mu \nabla_\nu)u^\rho = R^\rho{}_{\sigma\nu\mu} u^\sigma$. Para $B_{\mu\nu} = \nabla_\nu u_\mu$, derive ao longo de $u^\sigma$:
$$u^\sigma \nabla_\sigma B_{\mu\nu} = u^\sigma \nabla_\sigma \nabla_\nu u_\mu = u^\sigma \nabla_\nu \nabla_\sigma u_\mu + R^\rho{}_{\mu\nu\sigma} u_\rho u^\sigma.$$
Reescreva $u^\sigma \nabla_\nu \nabla_\sigma u_\mu = \nabla_\nu(u^\sigma \nabla_\sigma u_\mu) - (\nabla_\nu u^\sigma)(\nabla_\sigma u_\mu) = 0 - B^\sigma{}_\nu B_{\mu\sigma}$ usando a equação da geodésica $u^\sigma \nabla_\sigma u_\mu = 0$. Contraindo com $g^{\mu\nu}$ (usando $g^{\mu\nu}B_{\mu\nu} = \theta$ e $g^{\mu\nu}R^\rho{}_{\mu\nu\sigma}u_\rho u^\sigma = -R_{\rho\sigma}u^\rho u^\sigma$), obtém-se
$$\frac{d\theta}{d\tau} = -B^{\sigma\mu}B_{\mu\sigma} - R_{\mu\nu}u^\mu u^\nu.$$
Substitua a decomposição ortogonal $B_{\mu\nu} = \frac{1}{3}\theta h_{\mu\nu} + \sigma_{\mu\nu} + \omega_{\mu\nu}$ (onde $h^{\mu\nu}h_{\mu\nu} = 3$, $\sigma_{\mu\nu}$ é simétrico e sem traço e $\omega_{\mu\nu}$ é antissimétrico): os termos cruzados se anulam e $B^{\sigma\mu}B_{\mu\sigma} = \frac{1}{3}\theta^2 + \sigma_{\mu\nu}\sigma^{\mu\nu} - \omega_{\mu\nu}\omega^{\mu\nu}$, resultando na equação de Raychaudhuri exata!

Agora imponha $\omega_{\mu\nu} = 0$ e $R_{\mu\nu}u^\mu u^\nu \ge 0$. Como $\sigma_{\mu\nu}$ é puramente espacial, $\sigma_{\mu\nu}\sigma^{\mu\nu} \ge 0$, logo
$$\frac{d\theta}{d\tau} \le -\frac{1}{3}\theta^2.$$
Para $\theta(0) = \theta_0 < 0$, $\theta(\tau)$ permanece estritamente negativo, então dividindo por $\theta^2 > 0$ obtém-se $\frac{d}{d\tau}\!\left(\frac{1}{\theta}\right) = -\frac{1}{\theta^2}\frac{d\theta}{d\tau} \ge \frac{1}{3}$. Integrando de 0 a $\tau$, obtém-se
$$\frac{1}{\theta(\tau)} \ge \frac{1}{\theta_0} + \frac{\tau}{3} = -\frac{1}{|\theta_0|} + \frac{\tau}{3}.$$
À medida que $\tau$ se aproxima de $\frac{3}{|\theta_0|}$, o lado direito se aproxima de 0 por baixo, forçando $\theta(\tau) \to -\infty$ em algum $\tau_* \le \frac{3}{|\theta_0|}$! Para congruências nulas, o espaço de tela tem dimensão $n - 2 = 2$, substituindo $\frac{1}{3}\theta^2$ por $\frac{1}{2}\theta^2$ e resultando em $\lambda_* \le \frac{2}{|\theta_0|}$.

## Exemplo resolvido

Teste as quatro condições de energia em um fluido cosmológico com $\rho = 10$ e $p = -4$ ($w = -0.4$) e calcule uma cota de cáustica:
- **NEC** ($\rho + p \ge 0$): $10 + (-4) = 6 \ge 0$ — **vale**.
- **WEC** ($\rho \ge 0$ e $\rho + p \ge 0$): $10 \ge 0$ e $6 \ge 0$ — **vale**.
- **DEC** ($\rho \ge |p|$): $10 \ge 4$ — **vale**.
- **SEC** ($\rho + 3p \ge 0$): $10 + 3(-4) = -2 < 0$ — **violada!** (De fato, qualquer fluido de energia escura com $w < -1/3$ viola a SEC e causa aceleração cósmica em vez de desaceleração!)
Para uma congruência de poeira irrotacional ($\rho = 10, p = 0$, SEC vale) começando com convergência inicial $\theta_0 = -0.6\,\text{s}^{-1}$, o teorema da focalização garante uma cáustica dentro do tempo próprio $\tau_* \le \frac{3}{0.6} = 5\,\text{s}$.

## Contraexemplo

Tanto a **irrotacionalidade ($\omega_{\mu\nu} = 0$)** quanto a **condição de energia ($R_{\mu\nu}u^\mu u^\nu \ge 0$)** são indispensáveis para a focalização e a formação de singularidades! Primeiro, o **espaço-tempo de de Sitter** (constante cosmológica puramente positiva $\Lambda > 0$, equivalente a $p = -\rho < 0$) viola a SEC ($\rho + 3p = -2\rho < 0$) e tem $R_{\mu\nu}u^\mu u^\nu = -\Lambda < 0$: o espaço-tempo de de Sitter é completamente **geodesicamente completo**, com zero singularidades! Segundo, o **universo rotativo de Gödel** satisfaz WEC e SEC com poeira mais $\Lambda$ negativo, mas sua congruência de matéria tem **vorticidade** não nula $\omega_{\mu\nu}\omega^{\mu\nu} > 0$, cuja repulsão centrífuga equilibra a atração gravitacional, de modo que o espaço-tempo de Gödel é geodesicamente completo e livre de singularidades!

### Erro comum

Os estudantes frequentemente interpretam os teoremas de singularidade de Penrose-Hawking como provando que um **invariante de curvatura** (como $R_{\mu\nu\rho\sigma}R^{\mu\nu\rho\sigma}$) explode para o infinito. Tecnicamente, os teoremas de singularidade provam a **incompletude geodésica** (existência de uma geodésica causal que termina em parâmetro afim finito); embora a explosão da curvatura seja o mecanismo físico nas singularidades de Schwarzschild e do Big Bang em FLRW, a incompletude geodésica também pode ocorrer em um horizonte de Cauchy ou em uma fronteira cônica/extensível!

## Conceitos relacionados

Esta lição se baseia em Conservação do tensor de energia-momento e equações de campo de Einstein e em Teoremas de comparação e Bonnet-Myers. Ela é a base da análise causal global e da termodinâmica de buracos negros.
