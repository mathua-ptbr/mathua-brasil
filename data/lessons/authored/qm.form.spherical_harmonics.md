# Harmônicos esféricos e funções de onda angulares

Representar os autoestados de momento angular $|\ell, m\rangle$ sobre a esfera unitária $S^2$ produz os harmônicos esféricos $Y_\ell^m(\theta, \phi) = \langle\theta, \phi|\ell, m\rangle$. Eles governam a geometria angular dos orbitais atômicos $s, p, d, f$, dos espectros rotacionais de moléculas diatômicas e dos padrões de radiação multipolar. Cada $Y_\ell^m$ se fatora em uma função de Legendre associada de $\cos\theta$ multiplicada pela fase azimutal $e^{im\phi}$, carregando paridade espacial definida $(-1)^\ell$ e ortonormalidade exata sobre o ângulo sólido $\mathrm{d}\Omega = \sin\theta\,\mathrm{d}\theta\,\mathrm{d}\phi$.

## Operadores diferenciais angulares e quantização azimutal

Em coordenadas esféricas, $\hat{L}_z = -i\hbar\,\partial/\partial\phi$ fornece $\Phi_m(\phi) = (2\pi)^{-1/2}e^{im\phi}$. A univocidade $\Phi(\phi + 2\pi) = \Phi(\phi)$ exige $e^{i2\pi m} = 1$, quantizando $m$ estritamente em números inteiros.

## Estrutura das funções de Legendre associadas, paridade e nós angulares

Separando $Y_\ell^m(\theta, \phi) = \Theta_\ell^m(\theta)\Phi_m(\phi)$ obtêm-se as funções de Legendre associadas $P_\ell^{|m|}(\cos\theta)$. Sob inversão ($\theta \to \pi - \theta$, $\phi \to \phi + \pi$), $Y_\ell^m$ tem paridade $(-1)^\ell$ e $\ell$ superfícies nodais angulares totais ($|m|$ planos azimutais nos orbitais reais mais $\ell - |m|$ cones polares).

## Ortonormalidade e distribuições de probabilidade angulares

Os harmônicos esféricos satisfazem $\int_{S^2} Y_{\ell'}^{m'*} Y_\ell^m\,\mathrm{d}\Omega = \delta_{\ell\ell'}\delta_{mm'}$. Como $|e^{im\phi}|^2 = 1$, todo autoestado puro $|\ell, m\rangle$ tem densidade de probabilidade axisimétrica $|Y_\ell^m(\theta, \phi)|^2$ independente de $\phi$.

## Definição

Com polar $\theta \in [0, \pi]$, azimute $\phi \in [0, 2\pi)$ e $\mathrm{d}\Omega = \sin\theta\,\mathrm{d}\theta\,\mathrm{d}\phi$ ($\mathrm{sr}$ adimensional), os harmônicos esféricos de Condon-Shortley ($\mathrm{sr^{-1/2}}$) obedecem
$$\hat{L}^2 Y_\ell^m = \ell(\ell + 1)\hbar^2 Y_\ell^m, \qquad \hat{L}_z Y_\ell^m = m\hbar Y_\ell^m, \qquad Y_\ell^m(\pi - \theta, \phi + \pi) = (-1)^\ell Y_\ell^m(\theta, \phi),$$
com $Y_0^0 = \frac{1}{\sqrt{4\pi}}$, $Y_1^0 = \sqrt{\frac{3}{4\pi}}\cos\theta$ e $Y_1^{\pm 1} = \mp\sqrt{\frac{3}{8\pi}}\sin\theta\,e^{\pm i\phi}$.

## Dedução

Em $m = \ell$, $\hat{L}_+ Y_\ell^\ell = 0$ fornece $f'(\theta) - \ell\cot\theta\,f(\theta) = 0 \implies Y_\ell^\ell \propto \sin^\ell\theta\,e^{i\ell\phi}$. Aplicando repetidamente $\hat{L}_-$ constroem-se todos os $m$ inferiores. Sob inversão, $\cos(\pi - \theta) = -\cos\theta$ acrescenta $(-1)^{\ell - |m|}$ e $e^{im(\phi + \pi)}$ acrescenta $(-1)^m$, resultando na paridade global $(-1)^\ell$.

## Exemplo resolvido

Para $\psi = \frac{3}{5}Y_1^0 + \frac{4}{5}Y_1^1$, determine $\langle L^2\rangle/\hbar^2$, $\langle L_z\rangle/\hbar$, a paridade e a calota polar $P(0 \le \theta \le \pi/3)$ para $Y_1^0$.

1. Ambos os termos têm $\ell = 1$, fornecendo $\langle L^2\rangle = 2\hbar^2$, paridade ímpar $-1$ e $\langle L_z\rangle = (16/25)\hbar = 0,64\hbar$.
2. Para $Y_1^0 = \sqrt{3/(4\pi)}\cos\theta$: $P(0 \le \theta \le \pi/3) = \frac{3}{2}\int_0^{\pi/3}\cos^2\theta\sin\theta\,\mathrm{d}\theta = \frac{1}{2}(1 - \frac{1}{8}) = 0,4375$.

## Casos limites e validade

Para $\ell = 0$, $Y_0^0 = 1/\sqrt{4\pi}$ é isotrópico. Para $\ell \gg 1$ com $m = \pm\ell$, $|Y_\ell^\ell|^2 \propto \sin^{2\ell}\theta$ se estreita em um anel equatorial que corresponde a uma órbita clássica no plano $xy$. Campos externos quebram a simetria esférica e misturam $\ell$ ou removem a degenerescência em $m$.

### Erro comum

Os estudantes frequentemente omitem o jacobiano esférico $\sin\theta$ de $\mathrm{d}\Omega = \sin\theta\,\mathrm{d}\theta\,\mathrm{d}\phi$ durante a integração. Orbitais reais como $p_x \propto Y_1^{-1} - Y_1^1$ são superposições de $m = \pm 1$ em vez de autoestados de $\hat{L}_z$.

## Conceitos relacionados

Esta aula se baseia em Álgebra do momento angular orbital e Harmônicos esféricos. Ela leva diretamente à Equação de Schrödinger radial em potenciais centrais.
