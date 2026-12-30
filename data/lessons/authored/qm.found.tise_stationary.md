# Estados estacionários e a equação de Schrödinger independente do tempo

Sempre que um potencial $V(x)$ é independente do tempo, a equação de Schrödinger dependente do tempo se separa de forma limpa em fatores espacial e temporal. A EDO de autovalores espacial resultante — a equação de Schrödinger independente do tempo (TISE, na sigla em inglês) — fixa os níveis de energia quantizados $E_n$ e as autofunções estacionárias $\psi_n(x)$ de átomos, moléculas e poços quânticos. Embora a função de onda completa $\psi_n(x)e^{-iE_n t/\hbar}$ gire em fase complexa, toda densidade de probabilidade observável e todo valor esperado permanecem estritamente congelados no tempo, o que explica por que os elétrons atômicos no estado fundamental permanecem estáveis.

## Separação de variáveis e estados estacionários

Fazendo $\Psi(x,t) = \psi(x)\phi(t)$, a TDSE se divide em $\phi(t) = e^{-iEt/\hbar}$ e $-\frac{\hbar^2}{2m}\psi''(x) + V(x)\psi(x) = E\psi(x)$. Como $|\Psi(x,t)|^2 = |\psi(x)|^2$ é estático, toda medição de energia em $\Psi_n$ fornece $E_n$ com variância nula ($\sigma_E = 0$).

## Curvatura, pontos de retorno e nós

Escrevendo $\psi''(x) = [2m/\hbar^2][V(x) - E]\psi(x)$, vê-se que $\psi$ oscila em direção ao eixo com número de onda $k(x) = \sqrt{2m(E - V)}/\hbar$ nas regiões classicamente permitidas ($E > V$) e decai exponencialmente com $\kappa(x) = \sqrt{2m(V - E)}/\hbar$ nas regiões proibidas ($E < V$).

## Casamento de contorno e espectros de energia discretos

Em todo degrau de potencial finito, tanto $\psi$ quanto $\psi'$ são contínuos. Exigir $\psi(\pm\infty) = 0$ quantiza as energias ligadas ($E < V(\pm\infty)$) em níveis discretos ordenados pelo número de nós interiores: o $n$-ésimo estado ligado tem $n - 1$ nós.

## Definição

Para massa $m > 0$ ($\mathrm{kg}$) e potencial estático $V(x)$ ($\mathrm{J}$ ou $\mathrm{eV}$), a TISE unidimensional é
$$-\frac{\hbar^2}{2m}\frac{\mathrm{d}^2\psi}{\mathrm{d}x^2} + V(x)\psi(x) = E\psi(x)$$
com autovalor de energia real $E$ ($\mathrm{J}$ ou $\mathrm{eV}$) e autofunção espacial $\psi(x)$ ($\mathrm{m^{-1/2}}$). O número de onda local e a constante de decaimento ($\mathrm{m^{-1}}$) são
$$k(x) = \frac{\sqrt{2m(E - V(x))}}{\hbar} \quad (E > V), \qquad \kappa(x) = \frac{\sqrt{2m(V(x) - E)}}{\hbar} \quad (E < V).$$

## Dedução

Substitua $\Psi(x,t) = \psi(x)\phi(t)$ na TDSE e divida por $\psi(x)\phi(t)$:
$$i\hbar\frac{\phi'(t)}{\phi(t)} = -\frac{\hbar^2}{2m}\frac{\psi''(x)}{\psi(x)} + V(x) = E.$$
A EDO temporal separada fornece $\phi(t) = e^{-iEt/\hbar}$, enquanto a EDO espacial fornece $-\frac{\hbar^2}{2m}\psi'' + V\psi = E\psi$. Integrando $\psi^*\hat{H}\psi$ por partes, prova-se que $E = \frac{\hbar^2}{2m}\int|\psi'|^2\,\mathrm{d}x + \int V|\psi|^2\,\mathrm{d}x > V_{\min}$ estritamente para todo estado ligado normalizável.

## Exemplo resolvido

Um elétron está em um potencial constante $V_0 = 5.0\,\mathrm{eV}$ com $\hbar^2/(2m_e) = 0.0381\,\mathrm{eV\cdot nm^2}$. Encontre $k$ para $E = 8.81\,\mathrm{eV}$ e $\kappa$ para $E = 1.19\,\mathrm{eV}$.

1. Permitida ($E - V_0 = 3.81\,\mathrm{eV}$): $k = \sqrt{3.81/0.0381} = \sqrt{100} = 10.0\,\mathrm{nm^{-1}}$. Verificação de unidades: $\sqrt{\mathrm{eV}/(\mathrm{eV\cdot nm^2})} = \mathrm{nm^{-1}}$.
2. Proibida ($V_0 - E = 3.81\,\mathrm{eV}$): $\kappa = \sqrt{3.81/0.0381} = 10.0\,\mathrm{nm^{-1}}$, o que dá profundidade de penetração $1/e$ igual a $1/\kappa = 0.10\,\mathrm{nm}$.

## Casos limites e validade

Para $V \equiv 0$, $E = \hbar^2 k^2/(2m) \ge 0$ forma um espectro de espalhamento contínuo. Todo poço unidimensional puramente atrativo sustenta pelo menos um estado ligado ($E < V(\pm\infty)$). Potenciais dependentes do tempo $V(x,t)$ não admitem estados estacionários e exigem a resolução da TDSE completa.

### Erro comum

Os estudantes frequentemente pensam que $E$ pode ser igual a $V_{\min}$ ou imaginam que uma partícula em estado estacionário fica imóvel em repouso. A curvatura cinética de ponto zero sempre força $E > V_{\min}$ estritamente, enquanto estacionário significa $|\Psi|^2$ constante, e não $\langle p^2\rangle = 0$.

## Conceitos relacionados

Esta aula se baseia nos conceitos de Equação de Schrödinger dependente do tempo e Autovalores e autovetores. Ela leva diretamente a Valores esperados e teorema de Ehrenfest, Poço de potencial quadrado infinito e energias quantizadas e Espaço de Hilbert e notação bra-ket de Dirac.
