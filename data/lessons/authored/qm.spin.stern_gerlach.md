# Quantização de Stern-Gerlach e medição sequencial

Fazer um feixe de átomos de prata neutros passar por um campo magnético não homogêneo $\mathbf{B}(z)$ exerce uma força de dipolo magnético vertical $F_z = \mu_z(\partial B_z/\partial z)$ proporcional à projeção de spin $S_z$. Classicamente, dipolos orientados aleatoriamente formariam uma única faixa contínua; em vez disso, Stern e Gerlach observaram DUAS manchas discretas e nítidas ($S_z = \pm\hbar/2$), demonstrando diretamente a quantização espacial. Encadear filtros de Stern-Gerlach (SG) ao longo de eixos inclinados expõe o colapso projetivo do estado, a incompatibilidade das componentes de spin e a restauração do feixe por analisadores intermediários desalinhados.

## Força de dipolo magnético e separação espacial do feixe

Um elétron carrega momento magnético de spin $\boldsymbol{\mu}_s = -g_s\mu_B(\mathbf{S}/\hbar)$ ($g_s \approx 2$, magnéton de Bohr $\mu_B = e\hbar/(2m_e) = 9,274 \times 10^{-24}\,\mathrm{J/T}$). No gradiente $G = \partial B_z/\partial z$, átomos com $m_s = \pm\frac{1}{2}$ sentem forças opostas $F_z = \mp\mu_B G$, separando-se verticalmente por $\Delta z_{\text{sep}} = \mu_B G L^2/(M v^2)$ ao longo do comprimento do ímã $L$.

## Lei de transmissão do analisador inclinado ($\cos^2(\theta/2)$)

Se o Estágio 1 prepara $|+z\rangle$ e o Estágio 2 seleciona $|+\theta\rangle$ inclinado de um ângulo $\theta$ em relação a $+z$, a transmissão obedece a $P(+\theta|+z) = \cos^2(\theta/2)$ e $P(-\theta|+z) = \sin^2(\theta/2)$. Estados de spin ortogonais ficam separados por $180^\circ$, e não por $90^\circ$ como nos polarizadores ópticos.

## Cascatas sequenciais de Stern-Gerlach

Cada filtro SG ideal projeta o feixe em seu autoestado de saída, de modo que uma cadeia de $N$ estágios com ângulos relativos consecutivos $\theta_1, \dots, \theta_{N-1}$ transmite a fração $\prod_j \cos^2(\theta_j/2)$. Inserir um filtro $|+x\rangle$ entre filtros cruzados $|+z\rangle$ e $|-z\rangle$ eleva a transmissão de $0\%$ para $\cos^2(45^\circ)\cos^2(45^\circ) = 25\%$.

## Definição

Com $\mu_B = 9,274 \times 10^{-24}\,\mathrm{J/T}$, massa do átomo $M$ ($\mathrm{kg}$), gradiente $G = \partial B_z/\partial z$ ($\mathrm{T/m}$), comprimento do ímã $L$ ($\mathrm{m}$) e velocidade $v$ ($\mathrm{m/s}$): $F_z = \pm\mu_B G$ e $\Delta z_{\text{sep}} = \mu_B G L^2/(M v^2)$. Para analisadores SG+ separados por um ângulo $\theta = \arccos(\hat{\mathbf{n}}_1\cdot\hat{\mathbf{n}}_2) \in [0, \pi]$:
$$P(+\hat{\mathbf{n}}_2\,|\,+\hat{\mathbf{n}}_1) = \cos^2\!\left(\frac{\theta}{2}\right) = \frac{1 + \hat{\mathbf{n}}_1\cdot\hat{\mathbf{n}}_2}{2}, \qquad P(-\hat{\mathbf{n}}_2\,|\,+\hat{\mathbf{n}}_1) = \sin^2\!\left(\frac{\theta}{2}\right).$$

## Dedução

Alinhe $\hat{\mathbf{n}}_1 = \hat{\mathbf{z}}$ ($|+z\rangle = \binom{1}{0}$) e $\hat{\mathbf{n}}_2 = (\sin\theta, 0, \cos\theta)$. Resolver $(\hat{\mathbf{n}}_2\cdot\boldsymbol{\sigma})|+\theta\rangle = +|+\theta\rangle$ fornece $\beta/\alpha = (1 - \cos\theta)/\sin\theta = \tan(\theta/2)$, resultando em $|+\theta\rangle = \binom{\cos(\theta/2)}{\sin(\theta/2)}$ e na probabilidade de Born $P(+\theta|+z) = \cos^2(\theta/2)$.

## Exemplo resolvido

Um feixe não polarizado de $N_0 = 8000$ átomos de prata passa por três filtros SG: o Estágio 1 seleciona $|+z\rangle$, o Estágio 2 seleciona $|+60^\circ\rangle$ e o Estágio 3 seleciona $|-z\rangle$ ($120^\circ$ em relação a $+60^\circ$). Encontre $N_1, N_2, N_3$.

1. Não polarizado para $|+z\rangle$: $N_1 = 8000 \times 0,50 = 4000$.
2. $+z \to +60^\circ$: $N_2 = 4000\cos^2(30^\circ) = 4000(0,75) = 3000$.
3. $+60^\circ \to -z$ ($\theta = 120^\circ$): $N_3 = 3000\cos^2(60^\circ) = 3000(0,25) = 750$ átomos (contra 0 sem o Estágio 2).

## Casos limites e validade

Para $\theta = 0$, $\cos^2(0) = 1$ (medição repetível); para $\theta = \pi$, $\cos^2(\pi/2) = 0$. Usando $N$ analisadores intermediários avançando de 0 a $\pi$ em passos de $\pi/N$ obtém-se $[\cos^2(\pi/(2N))]^N \to 1$ quando $N \to \infty$ (condução do Zeno quântico). Stern-Gerlach aplica-se a átomos neutros porque as forças de Lorentz superam as forças de dipolo sobre elétrons livres.

### Erro comum

Os estudantes frequentemente usam a lei de Malus óptica $\cos^2\theta$ em vez de $\cos^2(\theta/2)$ para spin-1/2, prevendo $0\%$ de transmissão em $\theta = 90^\circ$ em vez de $50\%$. Estados ortogonais de spin-1/2 ficam em $\theta = 180^\circ$.

## Conceitos relacionados

Esta aula baseia-se em Spin meio do elétron e matrizes de Pauli e em Momentos de dipolo magnético e campos distantes. Ela leva diretamente a Emaranhamento quântico e desigualdades de Bell.
