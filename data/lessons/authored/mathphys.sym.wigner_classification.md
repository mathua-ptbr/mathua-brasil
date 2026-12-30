# Representações induzidas e a classificação de partículas de Wigner

O que é uma partícula elementar na física quântica relativística? Em 1939, Eugene Wigner deu uma resposta puramente matemática: uma partícula elementar é uma representação unitária irredutível do recobrimento universal do grupo de Poincaré $\widetilde{\mathcal{P}} = \mathbb{R}^{1,3} \rtimes \mathrm{SL}(2, \mathbb{C})$. Usando a teoria de representações induzidas de Mackey para produtos semidiretos com um subgrupo normal abeliano, Wigner classificou cada uma dessas representações por dois dados: uma órbita de Lorentz $\mathcal{O}_{p_0}$ no espaço de momentos (que determina a massa e o sinal da energia) e uma representação unitária irredutível do subgrupo estabilizador $H_{p_0} \subset \mathrm{SL}(2, \mathbb{C})$ chamado **pequeno grupo de Wigner** (que determina o spin ou a helicidade).

## Órbitas de momento sob SO+(1, 3)

Como o subgrupo de translações $\mathbb{R}^{1,3}$ é abeliano, seus caracteres são rotulados por quadrimomentos $p \in (\mathbb{R}^{1,3})^{*}$. O grupo de Lorentz restrito $\mathrm{SO}^{+}(1, 3)$ particiona o espaço de momentos em seis famílias de órbitas invariantes $\mathcal{O}_{p_0} = \{\Lambda p_0 : \Lambda \in \mathrm{SO}^{+}(1, 3)\}$:
1. **Hiperboloides massivos de energia positiva** $\mathcal{O}_m^+$: $p^2 = m^2 > 0$, $p^0 > 0$ (vetor de referência $p_0 = (m, 0, 0, 0)$).
2. **Hiperboloides massivos de energia negativa** $\mathcal{O}_m^-$: $p^2 = m^2 > 0$, $p^0 < 0$.
3. **Cone de luz futuro sem massa** $\mathcal{O}_0^+$: $p^2 = 0$, $p^0 > 0$ (vetor de referência $p_0 = (E, 0, 0, E)$).
4. **Cone de luz passado sem massa** $\mathcal{O}_0^-$: $p^2 = 0$, $p^0 < 0$.
5. **Hiperboloides taquiônicos do tipo espaço** $\mathcal{O}_{-\mu^2}$: $p^2 = -\mu^2 < 0$ (referência $p_0 = (0, 0, 0, \mu)$).
6. **Órbita de vácuo** $\mathcal{O}_{\mathrm{vac}}$: $p = 0$.

## Os pequenos grupos de Wigner para órbitas massivas e sem massa

Fixe um momento de referência $p_0 \in \mathcal{O}$ e defina seu **pequeno grupo** $H_{p_0} = \{A \in \mathrm{SL}(2, \mathbb{C}) : \Phi(A)p_0 = p_0\}$.
- Para uma **partícula massiva** ($p_0 = (m, 0, 0, 0)$), as matrizes que fixam $p_0$ são precisamente as rotações espaciais, logo $H_{p_0} = \mathrm{SU}(2)$ (ou $\mathrm{SO}(3)$ antes do levantamento). Suas representações unitárias irredutíveis são os espaços de spin $s$ de dimensão $(2s+1)$ $D^{(s)}$ ($s \in \frac{1}{2}\mathbb{Z}_{\ge 0}$), então uma partícula massiva de spin $s$ tem $2s+1$ estados de polarização!
- Para uma **partícula sem massa** ($p_0 = (E, 0, 0, E)$), as matrizes em $\mathrm{SL}(2, \mathbb{C})$ que fixam $X(p_0) = \operatorname{diag}(2E, 0)$ são matrizes triangulares superiores $\begin{pmatrix} e^{i\theta/2} & z \\ 0 & e^{-i\theta/2} \end{pmatrix}$ ($z \in \mathbb{C}$), formando o recobrimento duplo $\widetilde{\mathrm{ISO}}(2) \cong \mathbb{R}^2 \rtimes \mathrm{U}(1)$ do grupo euclidiano bidimensional!

## Espaços de Hilbert induzidos e quantização da helicidade

Partículas físicas sem massa de número finito de componentes têm o subgrupo de translações não compacto $\mathbb{R}^2 \subset \widetilde{\mathrm{ISO}}(2)$ agindo trivialmente (caso contrário, adquirem infinitas polarizações de spin contínuo). O que resta é uma representação unitária unidimensional de $\mathrm{U}(1)$: $e^{i\theta/2} \mapsto e^{i\lambda\theta}$ onde a **helicidade** $\lambda \in \frac{1}{2}\mathbb{Z}$ é quantizada! Como as representações irredutíveis de $\mathrm{U}(1)$ são unidimensionais, uma partícula sem massa com helicidade não nula $\lambda$ tem apenas **1** estado sob $\mathcal{P}_+^\uparrow$ (ou **2** estados $\pm|\lambda|$ quando a paridade é incluída, o que explica por que os fótons têm 2 polarizações em vez de $2(1)+1 = 3$!).

## Definição

Seja $\widetilde{\mathcal{P}} = \mathbb{R}^{1,3} \rtimes \mathrm{SL}(2, \mathbb{C})$. Para uma órbita de momento $\mathcal{O}_{p_0}$ com medida invariante de Lorentz $d\mu(p) = \frac{d^3\mathbf{p}}{2\omega_{\mathbf{p}}}$ ($\omega_{\mathbf{p}} = \sqrt{|\mathbf{p}|^2 + m^2}$), o **pequeno grupo de Wigner** é $H_{p_0} = \{A \in \mathrm{SL}(2, \mathbb{C}) : \Phi(A)p_0 = p_0\}$. Dada uma representação unitária $\sigma \colon H_{p_0} \to \mathrm{U}(V)$ e uma seção mensurável $L_p \in \mathrm{SL}(2, \mathbb{C})$ com $\Phi(L_p)p_0 = p$, a **representação induzida** age sobre $\mathcal{H} = L^2(\mathcal{O}_{p_0}, d\mu; V)$ por
$$\bigl(U(a, A)\psi\bigr)(p) = e^{ia\cdot p}\,\sigma\!\bigl(W(A, p)\bigr)\,\psi\bigl(\Phi(A)^{-1}p\bigr),$$
onde $W(A, p) = L_p^{-1} A L_{\Phi(A)^{-1}p} \in H_{p_0}$ é a **rotação de Wigner**.

## Teorema

**Teorema da Classificação de Wigner (Máquina de Mackey).** Toda representação unitária irredutível de $\widetilde{\mathcal{P}} = \mathbb{R}^{1,3} \rtimes \mathrm{SL}(2, \mathbb{C})$ é unitariamente equivalente a uma representação induzida $\operatorname{Ind}_{\mathbb{R}^{1,3}\rtimes H_{p_0}}^{\widetilde{\mathcal{P}}}(e^{ip_0\cdot(\cdot)} \otimes \sigma)$ determinada de forma única por uma órbita de momento $\mathcal{O}_{p_0}$ e uma classe de equivalência de representações unitárias irredutíveis $\sigma$ de $H_{p_0}$. Em particular:
1. Partículas físicas massivas ($m > 0, p^0 > 0$) são classificadas pela massa $m > 0$ e pelo spin $s \in \{0, \frac{1}{2}, 1, \dots\}$ com $2s+1$ estados internos.
2. Partículas físicas sem massa ($m = 0, p^0 > 0$, polarização finita) são classificadas por uma única helicidade quantizada $\lambda \in \frac{1}{2}\mathbb{Z}$ (1 estado por $\lambda$; 2 estados $\pm|\lambda|$ sob paridade).

## Demonstração

Verificamos a unitariedade e a propriedade de homomorfismo da representação induzida, e deduzimos explicitamente o pequeno grupo sem massa. Primeiro verificamos $W(A, p) = L_p^{-1} A L_{\Phi(A)^{-1}p} \in H_{p_0}$: aplicando $\Phi$ a $p_0$ obtemos
$$\Phi(L_p^{-1})\Phi(A)\Phi(L_{\Phi(A)^{-1}p})p_0 = \Phi(L_p^{-1})\Phi(A)\Phi(A)^{-1}p = \Phi(L_p^{-1})p = p_0,$$
confirmando $W(A, p) \in H_{p_0}$. Em seguida verificamos a composição do cociclo $W(A_1 A_2, p) = L_p^{-1} A_1 A_2 L_{\Phi(A_1 A_2)^{-1}p} = (L_p^{-1} A_1 L_{\Phi(A_1)^{-1}p})(L_{\Phi(A_1)^{-1}p}^{-1} A_2 L_{\Phi(A_2)^{-1}\Phi(A_1)^{-1}p}) = W(A_1, p)\,W(A_2, \Phi(A_1)^{-1}p)$. Usando que $\sigma$ é um homomorfismo e $a_1\cdot p + a_2\cdot(\Phi(A_1)^{-1}p) = (a_1 + \Phi(A_1)a_2)\cdot p$ obtemos imediatamente $U(a_1, A_1)U(a_2, A_2) = U((a_1, A_1)(a_2, A_2))$. A unitariedade segue porque $\sigma(W(A, p))$ é unitária sobre $V$, $|e^{ia\cdot p}| = 1$ e $d\mu(p) = d^3\mathbf{p}/(2\omega_{\mathbf{p}})$ é $\mathrm{SO}^{+}(1, 3)$-invariante.

Para identificar o pequeno grupo sem massa em $p_0 = (E, 0, 0, E)$, resolvemos $A X(p_0) A^{*} = X(p_0)$ para $A = \begin{pmatrix} a & b \\ c & d \end{pmatrix} \in \mathrm{SL}(2, \mathbb{C})$ com $X(p_0) = \begin{pmatrix} 2E & 0 \\ 0 & 0 \end{pmatrix}$:
$$A X(p_0) A^{*} = 2E \begin{pmatrix} |a|^2 & a\bar{c} \\ c\bar{a} & |c|^2 \end{pmatrix} = \begin{pmatrix} 2E & 0 \\ 0 & 0 \end{pmatrix}.$$
Isso força $c = 0$ e $|a| = 1$, logo $a = e^{i\theta/2}$ e $\det A = ad = 1$ força $d = e^{-i\theta/2}$, enquanto $b \in \mathbb{C}$ é arbitrário! Tomando $z = b e^{i\theta/2}$ obtemos o produto semidireto $\mathbb{C} \rtimes \mathrm{U}(1) \cong \widetilde{\mathrm{ISO}}(2)$. Como $\theta \mapsto \theta + 2\pi$ leva $A \mapsto -A$ e $\theta \mapsto \theta + 4\pi$ retorna a $+I$, caracteres unitários unidimensionais com translações em $b$ triviais satisfazem $\chi(e^{i\theta/2}) = e^{i\lambda\theta}$ com $2\lambda \in \mathbb{Z}$, quantizando a helicidade em semi-inteiros $\lambda \in \frac{1}{2}\mathbb{Z}$.

## Exemplo resolvido

Compare as contagens de polarização de um bóson tensorial massivo de spin 2 versus um gráviton sem massa (helicidade $\pm 2$, invariante por paridade) e de um bóson vetorial massivo de spin 1 ($W/Z$) versus um fóton sem massa (helicidade $\pm 1$, invariante por paridade):
- Spin massivo $s = 1$: o pequeno grupo $\mathrm{SU}(2)$ dá $2(1) + 1 = 3$ polarizações (duas transversais mais uma longitudinal).
- Fóton sem massa ($|\lambda| = 1$): o pequeno grupo $\widetilde{\mathrm{ISO}}(2)$ com translações triviais dá 1 estado por helicidade, totalizando 2 polarizações ($\lambda = +1, -1$) sob paridade.
- Spin massivo $s = 2$: $2(2) + 1 = 5$ polarizações, enquanto um gráviton sem massa ($|\lambda| = 2$) tem apenas 2 polarizações ($\lambda = +2, -2$).

## Contraexemplo

Se mantivermos o subgrupo de translações não compacto $\mathbb{R}^2 \subset \widetilde{\mathrm{ISO}}(2)$ agindo de forma **não trivial** sobre a órbita sem massa $\mathcal{O}_0^+$, obtemos as **representações de spin contínuo** de Wigner, rotuladas por um raio positivo $\rho > 0$ no dual de $\mathbb{R}^2$. Tais representações continuam sendo representações unitárias irredutíveis perfeitamente válidas de $\widetilde{\mathcal{P}}$, mas carregam uma **torre infinita de helicidades** (todas as helicidades inteiras ou todas as semi-inteiras simultaneamente!) em um momento fixo $p_0$, deixando de corresponder a qualquer partícula sem massa de polarização finita observada. De modo semelhante, sobre a órbita taquiônica $p^2 = -\mu^2 < 0$, o pequeno grupo é o grupo não compacto $\mathrm{SL}(2, \mathbb{R}) \cong \mathrm{SU}(1, 1)$, cujas representações unitárias não triviais são todas de dimensão infinita!

### Erro comum

Os estudantes frequentemente supõem que uma partícula sem massa de spin $s$ tem $2s + 1$ estados de spin, assim como uma partícula massiva, esquecendo que não existe referencial de repouso quando $m = 0$. A queda abrupta de $2s + 1$ estados (para $m > 0$) para 2 estados de helicidade $\pm s$ (para $m = 0$, $s > 0$) é controlada diretamente pela contração do pequeno grupo de $\mathrm{SU}(2)$ compacto para $\widetilde{\mathrm{ISO}}(2)$ não compacto.

## Conceitos relacionados

Esta aula se baseia em grupo de Poincaré, invariantes de Casimir e álgebra de Lie e representações induzidas. Ela fornece a base teórica de grupos para equações de onda relativísticas e teoria quântica de campos.
