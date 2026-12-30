# Equação de Schrödinger radial em potenciais centrais

Sempre que uma partícula se move em um potencial com simetria esférica $V(r)$ — como o átomo de Coulomb, o oscilador harmônico isotrópico 3D ou o poço nuclear esférico —, a simetria de rotação separa a EDP de Schrödinger 3D em harmônicos esféricos $Y_\ell^m(\theta, \phi)$ e uma EDO radial para $u(r) = r R(r)$ em $r \in [0, \infty)$. O movimento angular deixa uma barreira centrífuga repulsiva $\hbar^2\ell(\ell + 1)/(2 m r^2)$ que afasta os estados de $\ell$ mais alto da origem e molda as camadas atômicas.

## Separação do laplaciano 3D e função radial reduzida

Fazendo $\psi = [u(r)/r]Y_\ell^m(\theta, \phi)$, elimina-se o termo $(2/r)R'$ do laplaciano esférico, reduzindo a dinâmica radial a uma equação de Schrödinger independente do tempo unidimensional $-\frac{\hbar^2}{2m}u'' + V_{\text{eff}}(r)u = E u$ em $r \ge 0$, com $u(0) = 0$ e $\int_0^\infty |u(r)|^2\,\mathrm{d}r = 1$.

## Barreira centrífuga e potencial efetivo

O potencial efetivo é $V_{\text{eff}}(r) = V(r) + \hbar^2\ell(\ell + 1)/(2 m r^2)$. Para $\ell = 0$, a barreira se anula, de modo que $R(0)$ pode ser não nulo; para $\ell \ge 1$, a barreira $1/r^2$ impõe $u(r) \sim r^{\ell + 1}$ ($R(r) \sim r^\ell$) próximo da origem.

## Densidade de probabilidade radial e caixa esférica 3D / oscilador

A densidade de probabilidade em casca esférica é $P(r) = |u(r)|^2 = r^2|R(r)|^2$. Em um poço esférico infinito 3D de raio $a$ com $\ell = 0$, $u_n(r) = \sqrt{2/a}\sin(n\pi r/a)$ fornece $E_n = n^2\pi^2\hbar^2/(2 m a^2)$. Em um oscilador harmônico isotrópico 3D, $E_N = (N + \frac{3}{2})\hbar\omega$ tem degenerescência de camada $\frac{1}{2}(N + 1)(N + 2)$.

## Definição

Em $r \in [0, \infty)$ ($\mathrm{m}$) com potencial central $V(r)$ ($\mathrm{J}$ ou $\mathrm{eV}$) e $u(r) = r R(r)$ ($\mathrm{m^{-1/2}}$):
$$-\frac{\hbar^2}{2m}\frac{\mathrm{d}^2 u}{\mathrm{d}r^2} + V_{\text{eff}}(r)\,u(r) = E\,u(r), \qquad V_{\text{eff}}(r) = V(r) + \frac{\hbar^2\ell(\ell + 1)}{2 m r^2},$$
com $u(0) = 0$, $P(r) = |u(r)|^2 = r^2|R(r)|^2$ ($\mathrm{m^{-1}}$) e escala para $r$ pequeno $u(r) \propto r^{\ell + 1}$.

## Dedução

Em coordenadas esféricas, $-\frac{\hbar^2}{2m}\nabla^2 = -\frac{\hbar^2}{2m}\frac{1}{r^2}\partial_r(r^2\partial_r) + \hat{L}^2/(2 m r^2)$. Substituindo $\psi = [u(r)/r]Y_\ell^m$, trocando $\hat{L}^2 \to \ell(\ell + 1)\hbar^2$ e observando que $\frac{1}{r^2}(r^2(u/r)')' = u''/r$, obtém-se $-\frac{\hbar^2}{2m}u'' + V_{\text{eff}}u = E u$. Quando $r \to 0$ (supondo $r^2 V(r) \to 0$), $u'' \approx \ell(\ell + 1)u/r^2$ fornece $r^{\ell+1}$ ou $r^{-\ell}$; a integrabilidade quadrática e a regularidade na origem eliminam $r^{-\ell}$, forçando $u(0) = 0$.

## Exemplo resolvido

Para um oscilador harmônico isotrópico 3D ($\hbar\omega = 0,40\,\mathrm{eV}$), encontre $E_3$ e a degenerescência $g_3$. Separadamente, calcule a barreira centrífuga $V_{\text{cent}}$ para $\ell = 2$ em $r = 0,50\,\mathrm{nm}$ quando $\hbar^2/(2m) = 0,04\,\mathrm{eV\cdot nm^2}$.

1. Oscilador 3D ($N = 3$): $E_3 = (3 + 1,5)(0,40) = 1,80\,\mathrm{eV}$ e $g_3 = (4 \times 5)/2 = 10$ estados.
2. Energia centrífuga ($\ell(\ell + 1) = 6$): $V_{\text{cent}} = (0,04)(6)/(0,50)^2 = 0,96\,\mathrm{eV}$. Verificação de unidades: $(\mathrm{eV\cdot nm^2})/\mathrm{nm^2} = \mathrm{eV}$.

## Casos limites e validade

Para $\ell = 0$, $u(0) = 0$ transforma o problema radial 3D no setor de paridade ímpar de um potencial simétrico 1D — razão pela qual um poço esférico finito 3D NÃO tem estado ligado a menos que $z_0 > \pi/2$. Quando $\hbar \to 0$ com $L = \hbar\sqrt{\ell(\ell + 1)}$ fixo, $V_{\text{eff}}(r) \to V(r) + L^2/(2 m r^2)$ recupera o potencial efetivo central clássico.

### Erro comum

Os estudantes frequentemente maximizam $|\psi(r)|^2 = |R(r)|^2$ em vez de $P(r) = r^2|R(r)|^2$ ao encontrar o raio mais provável. Como o volume da casca $4\pi r^2\,\mathrm{d}r$ se anula em $r = 0$, o orbital $1s$ do hidrogênio tem pico em $r = a_0$, embora $|R_{10}(0)|^2$ seja máximo.

## Conceitos relacionados

Esta aula se baseia em Harmônicos esféricos e funções de onda angulares e em Redução de força central e potencial efetivo. Ela leva diretamente ao Espectro de energia e degenerescência do átomo de hidrogênio.
