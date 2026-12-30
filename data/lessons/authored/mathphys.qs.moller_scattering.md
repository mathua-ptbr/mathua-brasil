# Teoria do espalhamento, operadores de onda de Moller e matriz S

Em experimentos de colisão, as partículas se movem essencialmente livremente no passado distante ($t \to -\infty$), interagem brevemente dentro do alcance de um potencial $V$ e emergem como partículas livres no futuro distante ($t \to +\infty$). A teoria matemática do espalhamento torna essa imagem assintótica exata ao comparar o grupo unitário de interação $e^{-itH}$ com o grupo livre $e^{-itH_0}$ por meio dos operadores de onda de Moller $\Omega_{\pm}$. Seu produto $S = \Omega_+^{*}\Omega_-$ define o operador de espalhamento (matriz $S$), cuja unitariedade codifica a conservação de probabilidade e cujos autovalores fornecem deslocamentos de fase e seções de choque mensuráveis.

## Operadores de onda de Moller e entrelaçamento

Sejam $H_0 = -\Delta$ e $H = H_0 + V$ autoadjuntos em $\mathcal{H} = L^2(\mathbb{R}^d)$. Um estado $\psi \in \mathcal{H}$ é assintoticamente livre quando $t \to \pm\infty$ se existe $\phi_\pm \in \mathcal{H}$ com $\|e^{-itH}\psi - e^{-itH_0}\phi_\pm\| \to 0$. A unitariedade de $e^{itH}$ reescreve isso como $\psi = \lim_{t \to \pm\infty} e^{itH}e^{-itH_0}\phi_\pm$. Assim, os **operadores de onda de Moller** são definidos pelos limites fortes
$$\Omega_{\pm}(H, H_0) = \operatorname*{s-lim}_{t \to \mp\infty} e^{itH} e^{-itH_0} P_{\mathrm{ac}}(H_0)$$
(convenção da física: $\Omega_+$ leva estados assintóticos de entrada em $t \to -\infty$ a estados de interação em $t = 0$, enquanto $\Omega_-$ leva estados de saída em $t \to +\infty$; alguns textos de matemática invertem o sinal do subscrito). Sempre que esses limites existem, $\Omega_{\pm}$ são isometrias parciais que satisfazem a relação de entrelaçamento $e^{-isH}\Omega_{\pm} = \Omega_{\pm}e^{-isH_0}$, de modo que $H$ restrito a $\operatorname{Ran}(\Omega_{\pm})$ é unitariamente equivalente a $H_0$ em $\mathcal{H}_{\mathrm{ac}}(H_0)$.

## O método de Cook e a existência para alcance curto

Quão rápido $V(x)$ deve decair no infinito para que $\Omega_{\pm}$ existam? Pelo critério de Cook, derivar $W(t)\phi = e^{itH}e^{-itH_0}\phi$ dá $\frac{d}{dt}W(t)\phi = ie^{itH}Ve^{-itH_0}\phi$, de modo que $\int_{\pm T}^{\pm\infty} \|Ve^{-itH_0}\phi\|\,dt < \infty$ em um conjunto denso implica convergência em norma. Como os pacotes de onda livres se dispersam segundo $\|e^{-itH_0}\phi\|_\infty = O(|t|^{-d/2})$ e viajam balisticamente a uma distância $|x| \sim |t|$, potenciais de alcance curto que decaem como $|V(x)| \le C(1 + |x|)^{-1-\varepsilon}$ ($\varepsilon > 0$) satisfazem a condição de Cook. Potenciais de Coulomb de alcance longo $V(x) \sim r^{-1}$ a violam e exigem operadores de onda de Dollard modificados com uma correção de fase logarítmica.

## Completude assintótica, unitariedade da matriz S e deslocamentos de fase

Os operadores de onda são **assintoticamente completos** quando $\operatorname{Ran}(\Omega_+) = \operatorname{Ran}(\Omega_-) = \mathcal{H}_{\mathrm{ac}}(H)$ e $\sigma_{\mathrm{sc}}(H) = \emptyset$: todo estado não ligado se espalha tanto para frente quanto para trás no tempo. Sob completude assintótica, o **operador de espalhamento** $S = \Omega_{-}^{*}\Omega_{+}$ (que leva estados de entrada a estados de saída) é **unitário** em $\mathcal{H}_{\mathrm{ac}}(H_0)$ e comuta com $H_0$. Em um potencial central, $S$ se diagonaliza em ondas parciais de momento angular $\ell$ como $S_\ell(k) = e^{2i\delta_\ell(k)}$, onde $\delta_\ell(k) \in \mathbb{R}$ é o deslocamento de fase; o teorema óptico relaciona a seção de choque total a $\operatorname{Im} f(0)$.

## Definição

Sejam $H_0$ e $H$ operadores autoadjuntos em $\mathcal{H}$ com projeção absolutamente contínua $P_{\mathrm{ac}}(H_0)$. Os **operadores de onda de Moller** (quando os limites fortes existem) são
$$\Omega_{\pm} = \operatorname*{s-lim}_{t \to \mp\infty} e^{itH}e^{-itH_0}P_{\mathrm{ac}}(H_0).$$
Eles são **assintoticamente completos** se $\operatorname{Ran}(\Omega_+) = \operatorname{Ran}(\Omega_-) = \mathcal{H}_{\mathrm{ac}}(H) = \mathcal{H}_{\mathrm{pp}}(H)^{\perp}$. O **operador de espalhamento** (matriz $S$) é $S = \Omega_{-}^{*}\Omega_{+}$.

## Teorema

**Isometria, entrelaçamento e unitariedade de $S$.** Suponha que $\Omega_{+}$ e $\Omega_{-}$ existam em $\mathcal{H}_{\mathrm{ac}}(H_0) = \mathcal{H}$. Então:
1. $\Omega_{\pm}$ são isometrias ($\Omega_{\pm}^{*}\Omega_{\pm} = I$) com $\operatorname{Ran}(\Omega_{\pm}) \subset \mathcal{H}_{\mathrm{pp}}(H)^{\perp}$;
2. $e^{-isH}\Omega_{\pm} = \Omega_{\pm}e^{-isH_0}$ para todo $s \in \mathbb{R}$;
3. A matriz $S$, $S = \Omega_{-}^{*}\Omega_{+}$, é unitária em $\mathcal{H}$ se e somente se $\operatorname{Ran}(\Omega_+) = \operatorname{Ran}(\Omega_-)$.

## Demonstração

Para (1), a unitariedade de $e^{itH}e^{-itH_0}$ dá $\|e^{itH}e^{-itH_0}\phi\| = \|\phi\|$ para todo $t$; tomar $t \to \mp\infty$ preserva a norma, logo $\|\Omega_{\pm}\phi\| = \|\phi\|$ e $\Omega_{\pm}^{*}\Omega_{\pm} = I$. Se $H\chi = E\chi$ é um estado ligado, então $\langle \chi, \Omega_{\pm}\phi \rangle = \lim_{t \to \mp\infty} e^{-iEt}\langle \chi, e^{-itH_0}\phi \rangle = 0$ pelo lema de Riemann-Lebesgue (já que $\phi \in \mathcal{H}_{\mathrm{ac}}(H_0)$), de modo que $\operatorname{Ran}(\Omega_{\pm}) \perp \mathcal{H}_{\mathrm{pp}}(H)$.

Para (2), para qualquer $s \in \mathbb{R}$ e $\phi \in \mathcal{H}$,
$$e^{-isH}\Omega_{\pm}\phi = \lim_{t \to \mp\infty} e^{i(t-s)H}e^{-i(t-s)H_0}e^{-isH_0}\phi = \Omega_{\pm}e^{-isH_0}\phi.$$

Para (3), note que $P_{\pm} = \Omega_{\pm}\Omega_{\pm}^{*}$ são as projeções ortogonais sobre $\operatorname{Ran}(\Omega_{\pm})$. Então
$$S^{*}S = \Omega_{+}^{*}\Omega_{-}\Omega_{-}^{*}\Omega_{+} = \Omega_{+}^{*}P_{-}\Omega_{+}, \qquad SS^{*} = \Omega_{-}^{*}\Omega_{+}\Omega_{+}^{*}\Omega_{-} = \Omega_{-}^{*}P_{+}\Omega_{-}.$$
Se $\operatorname{Ran}(\Omega_+) = \operatorname{Ran}(\Omega_-)$, então $P_{-} = P_{+}$ age como a identidade em $\operatorname{Ran}(\Omega_+)$, dando $S^{*}S = \Omega_{+}^{*}\Omega_{+} = I$ e $SS^{*} = \Omega_{-}^{*}\Omega_{-} = I$, logo $S$ é unitária. Reciprocamente, se $S^{*}S = I$, então $\|\Omega_{-}^{*}\Omega_{+}\phi\| = \|\Omega_{+}\phi\|$ para todo $\phi$, o que significa $P_{-}\Omega_{+}\phi = \Omega_{+}\phi$, logo $\operatorname{Ran}(\Omega_+) \subset \operatorname{Ran}(\Omega_-)$; $SS^{*} = I$ dá a inclusão reversa.

## Exemplo resolvido

Considere o espalhamento unidimensional por uma barreira simétrica com matriz $S$ de camada de energia $2 \times 2$
$$S(k) = \begin{pmatrix} r & t \\ t & r \end{pmatrix}, \qquad t = \frac{3}{5}e^{i\phi}, \quad r = \frac{4i}{5}e^{i\phi}.$$
Verifique a unitariedade diretamente:
$$|t|^2 + |r|^2 = \frac{9}{25} + \frac{16}{25} = 1, \qquad r^{*}\,t + t^{*}\,r = \left(-\frac{4i}{5}\right)\left(\frac{3}{5}\right) + \left(\frac{3}{5}\right)\left(\frac{4i}{5}\right) = 0.$$
Assim, $S^{*}S = I_2$: a probabilidade de transmissão $T = |t|^2 = 0,36$ e a probabilidade de reflexão $R = |r|^2 = 0,64$ somam 1. No espalhamento em onda $s$ em 3D ($\ell = 0$) com número de onda $k = 2$ e deslocamento de fase $\delta_0 = \pi/6$, a seção de choque de onda parcial é $\sigma_0 = \frac{4\pi}{k^2}\sin^2\delta_0 = \frac{4\pi}{4}\cdot\frac{1}{4} = \frac{\pi}{4}$.

## Contraexemplo

Para o potencial de Coulomb de alcance longo $V(x) = -Z/|x|$ em $\mathbb{R}^3$, os operadores de onda de Moller usuais $\Omega_{\pm} = \operatorname*{s-lim}_{t \to \mp\infty} e^{itH}e^{-itH_0}$ **não existem** sobre nenhum vetor não nulo $\phi \in L^2(\mathbb{R}^3)$ (Dollard, 1964). Ao longo de uma trajetória clássica $x(t) \approx 2pt$, a fase integrada do potencial $\int^t V(2ps)\,ds \sim \frac{-Z}{2|p|}\ln|t|$ diverge logaritmicamente quando $|t| \to \infty$, de modo que $e^{itH}e^{-itH_0}\phi$ oscila sem limite forte. É preciso substituir $e^{-itH_0}$ pela evolução modificada de Dollard $e^{-itH_0 - i\operatorname{sgn}(t)\frac{Z}{2|P|}\ln(2|t|P^2)}$ para restaurar a convergência.

### Erro comum

Os estudantes às vezes confundem a **existência** de $\Omega_{\pm}$ com a **completude assintótica** e afirmam que, se $\Omega_{\pm}$ existem, então $S = \Omega_{-}^{*}\Omega_{+}$ é automaticamente unitária. A existência garante apenas que $\Omega_{\pm}$ são isometrias, de modo que $\|S\phi\| \le \|\phi\|$; se $\operatorname{Ran}(\Omega_+) \neq \operatorname{Ran}(\Omega_-)$ (por exemplo, em um sistema multicanal com canais de captura omitidos), $S$ é apenas uma contração e falha em ser unitária.

## Conceitos relacionados

Esta aula se baseia no teorema de Stone e em grupos unitários fortemente contínuos e no espalhamento unidimensional e matrizes de transferência. Ela conecta a teoria espectral diretamente a observáveis de colisão em mecânica quântica e teoria quântica de campos.
