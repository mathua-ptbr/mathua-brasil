# Coordenadas de ação-ângulo e invariantes adiabáticos

Uma vez que a integrabilidade de Liouville-Arnold garante que o espaço de fase se folheia localmente em $n$-toros invariantes, as coordenadas de ação-ângulo transformam essa folheação geométrica em uma carta canônica de Darboux adaptada à dinâmica. As variáveis de ação $I_k$ medem as áreas simpléticas encerradas por laços fundamentais em cada toro e permanecem estritamente constantes sob o fluxo autônomo, enquanto as variáveis de ângulo conjugadas $\theta^k$ avançam linearmente com frequências $\omega_k(I) = \partial H/\partial I_k$. Ainda mais notavelmente, quando um parâmetro do sistema varia lentamente no tempo em comparação com o período orbital, as variáveis de ação permanecem quase constantes como invariantes adiabáticos, formando a ponte clássica para a quantização de Bohr-Sommerfeld.

## Integrais de ação como invariantes simpléticos de laço

Em um toro invariante regular $M_c \cong T^n$ dentro de $T^{*}Q$ com forma canônica $\theta_{\mathrm{can}} = \sum_{j=1}^n p_j\,dq^j$, escolha uma base de ciclos de homologia fundamentais $\gamma_1(c), \dots, \gamma_n(c) \in H_1(M_c; \mathbb{Z})$. A $k$-ésima **variável de ação** é a integral de laço
$$I_k(c) = \frac{1}{2\pi}\oint_{\gamma_k(c)} \sum_{j=1}^{n} p_j\,dq^j.$$
Como $M_c$ é lagrangiano, $\omega|_{M_c} = -d(\theta_{\mathrm{can}}|_{M_c}) = 0$, então $\theta_{\mathrm{can}}|_{M_c}$ é uma forma fechada em $M_c$. Pelo teorema de Stokes, $I_k(c)$ depende apenas da classe de homologia de $\gamma_k(c)$ e não da curva representante específica no toro. Para uma órbita periódica com um grau de liberdade que encerra área $A(E)$ no espaço de fase, $I(E) = A(E)/(2\pi)$ e sua derivada fornece o período de oscilação $T(E) = 2\pi\,dI/dE$.

## Conjugação canônica e construção de ângulos de Arnold-Mineur

A aplicação $c \mapsto I(c)$ é um difeomorfismo local próximo a qualquer toro regular, permitindo-nos expressar $H = H(I_1, \dots, I_n)$ puramente em termos das ações. Definindo uma função geradora $S(q, I) = \int_{q_0}^{q} \sum p_j(q', I)\,dq'^j$ ao longo de caminhos no toro, obtêm-se ângulos conjugados $\theta^k = \partial S/\partial I_k \pmod{2\pi}$. Ao redor do ciclo $\gamma_m$, $\Delta_{\gamma_m} S = 2\pi I_m$, então $\Delta_{\gamma_m} \theta^k = \partial(2\pi I_m)/\partial I_k = 2\pi \delta^k_m$. Consequentemente, $\omega = \sum_{k=1}^n dI_k \wedge d\theta^k$ (ou $\sum d\theta^k \wedge dI_k$ dependendo da ordenação) e as equações de Hamilton se reduzem a $\dot{I}_k = 0$ e $\dot{\theta}^k = \partial H/\partial I_k = \omega_k(I)$.

## Invariância adiabática sob deriva lenta de parâmetros

Suponha que $H = H(q, p; \lambda(\varepsilon t))$ dependa de um parâmetro externo que varia lentamente $\lambda$ com taxa $\varepsilon \ll 1$. Embora a energia $E(t)$ não seja mais conservada porque $\partial H/\partial t \neq 0$, transformando para variáveis de ação-ângulo instantâneas $(I, \theta)$ obtém-se $\dot{I} = -\varepsilon \dot{\lambda}\,\partial \tilde{S}/\partial \theta$, cuja média sobre o ângulo rápido $\theta$ se anula identicamente porque $\tilde{S}$ é periódica em $\theta$. Assim, $|I(t) - I(0)| = O(\varepsilon)$ em escalas de tempo longas $t \sim O(1/\varepsilon)$, explicando por que um pêndulo cuja corda é encurtada lentamente mantém $E/\omega$ constante.

## Definição

Seja $(M^{2n}, \omega = -d\theta_{\mathrm{can}}, H)$ um sistema Liouville-integrável com uma vizinhança $U \cong B \times T^n$ folheada por toros lagrangianos invariantes compactos $M_c$. Escolhendo uma base de ciclos que varia suavemente $\gamma_1(c), \dots, \gamma_n(c)$ para $H_1(M_c; \mathbb{Z})$, as **variáveis de ação** são
$$I_k(c) = \frac{1}{2\pi}\oint_{\gamma_k(c)} \theta_{\mathrm{can}}, \qquad k = 1, \dots, n,$$
com unidades de ação ($\text{J}\cdot\text{s}$). As coordenadas $(\theta^1, \dots, \theta^n, I_1, \dots, I_n)$ em $U$ são **coordenadas de ação-ângulo** se $\theta^k \in \mathbb{R}/2\pi\mathbb{Z}$, $\omega = \sum_{k=1}^n d\theta^k \wedge dI_k$ e $H$ depende apenas de $(I_1, \dots, I_n)$.

## Teorema

**Teorema de Ação-Ângulo (Arnold-Mineur).** Sob as hipóteses acima, a aplicação de ação $c \mapsto I(c)$ é um difeomorfismo local e existem coordenadas de ângulo suaves $\theta \colon U \to T^n$ tais que $(\theta, I)$ formam coordenadas de Darboux com $\omega = \sum_{k=1}^n d\theta^k \wedge dI_k$ e as equações de Hamilton assumem a forma
$$\dot{I}_k = 0, \qquad \dot{\theta}^k = \frac{\partial H}{\partial I_k}(I) = \omega_k(I).$$
Para $n = 1$, o período $T(E)$ da órbita fechada na energia $E$ satisfaz $T(E) = 2\pi \frac{dI}{dE}$.

## Demonstração

Como cada toro $M_c$ é lagrangiano, $\theta_{\mathrm{can}}|_{M_c}$ é fechada; portanto $I_k(c) = \frac{1}{2\pi}\oint_{\gamma_k(c)} \theta_{\mathrm{can}}$ depende apenas do toro $M_c$ e da classe de homologia $[\gamma_k]$. Escolha uma seção lagrangiana local $\Sigma \subset U$ transversal aos toros; para cada $x \in M_c$ integre $\theta_{\mathrm{can}}$ ao longo de um caminho em $M_c$ de $\Sigma \cap M_c$ até $x$, definindo $S(x) = \int_{x_0(c)}^x \theta_{\mathrm{can}}$. Essa função é multivalente em $M_c$ com períodos $\Delta_{\gamma_k} S = 2\pi I_k(c)$, então seu diferencial ao longo do toro está bem definido.

Em coordenadas nas quais $I_1, \dots, I_n$ parametrizam os toros, a forma $\theta_{\mathrm{can}} - dS$ se anula em todo vetor tangente a $M_c$ e, portanto, é igual a $\sum_{k=1}^n \theta^k\,dI_k$ para funções suaves $\theta^k$ definidas módulo $2\pi$ (já que deslocar $S$ por $2\pi I_m$ desloca $\theta^k$ por $2\pi \delta^k_m$). Tomando a derivada exterior, obtém-se
$$\omega = -d\theta_{\mathrm{can}} = -d\!\left(dS + \sum_{k=1}^n \theta^k\,dI_k\right) = \sum_{k=1}^n dI_k \wedge d\theta^k = -\sum_{k=1}^n d\theta^k \wedge dI_k$$
(fixando o sinal de modo que $\omega = \sum d\theta^k \wedge dI_k$ ao inverter o sinal de $\theta^k$). Como $\omega^n \neq 0$, os diferenciais $d\theta^k$ e $dI_k$ são linearmente independentes, confirmando que $c \mapsto I(c)$ é um difeomorfismo local. Como $H$ é constante em cada toro $M_c$, $H = H(I)$ depende apenas de $I$, dando $\dot{I}_k = -\partial H/\partial \theta^k = 0$ e $\dot{\theta}^k = \partial H/\partial I_k$. Para $n = 1$, $\omega_1 = dH/dI = 2\pi/T(E)$ fornece $T(E) = 2\pi\,dI/dE$.

## Exemplo resolvido

Para um oscilador harmônico unidimensional $H(q, p) = \frac{p^2}{2m} + \frac{1}{2}m\omega_0^2 q^2$ na energia $E$, a curva de nível é uma elipse com semieixos $a = \sqrt{2E/(m\omega_0^2)}$ e $b = \sqrt{2mE}$. Sua área encerrada no espaço de fase é $\pi a b = \frac{2\pi E}{\omega_0}$, então a variável de ação é
$$I = \frac{1}{2\pi}\oint p\,dq = \frac{E}{\omega_0}, \qquad H(I) = \omega_0 I.$$
Verifique a frequência: $\dot{\theta} = dH/dI = \omega_0$. Agora suponha que $\omega_0$ seja aumentado adiabaticamente de $\omega_i = 4\,\text{rad/s}$ para $\omega_f = 10\,\text{rad/s}$ partindo da energia inicial $E_i = 24\,\text{J}$. Como $I = E/\omega_0 = 24/4 = 6\,\text{J}\cdot\text{s}$ é adiabaticamente conservado, a energia final é $E_f = I\omega_f = 6 \times 10 = 60\,\text{J}$.

## Contraexemplo

A invariância adiabática falha através de uma **separatriz** onde o período orbital diverge ($T(E) \to \infty$). Para um pêndulo simples $H = \frac{p^2}{2m\ell^2} - mg\ell\cos\phi$, à medida que o parâmetro que varia lentamente empurra a trajetória através da separatriz $E = mg\ell$ que separa libração de rotação, a frequência $\omega(I) \to 0$, então nenhuma taxa de deriva de parâmetro $\varepsilon > 0$ permanece lenta em comparação com o período local $T(E)$. A ação salta descontinuamente por um fator $O(1)$ (especificamente dobrando ou reduzindo à metade através da órbita homoclínica) mesmo quando $\varepsilon \to 0$.

### Erro comum

Os estudantes frequentemente confundem invariância adiabática com conservação exata e assumem que $I(t)$ é estritamente constante sempre que $\lambda(t)$ varia suavemente. Na realidade, $I(t)$ é apenas aproximadamente constante a $O(\varepsilon)$ (e exponencialmente próximo para derivas analíticas longe de separatrizes); se $\lambda(t)$ oscila próximo a um harmônico da frequência natural $2\omega_0$, a ressonância paramétrica destrói a invariância adiabática e causa crescimento exponencial da energia.

## Conceitos relacionados

Esta lição se baseia na integrabilidade de Liouville-Arnold e nos toros invariantes. Ela conecta a dinâmica integrável clássica diretamente à quantização semiclássica de Bohr-Sommerfeld e à teoria de perturbação KAM.
