# Autoindutância e energia do campo magnético

Qualquer circuito elétrico percorrido por uma corrente $I$ cria um campo magnético cujo fluxo atravessa o próprio circuito. Como $\mathbf{B}$ é proporcional a $I$ no vácuo ou em meios lineares, esse enlace de fluxo próprio é proporcional a $I$, com constante de proporcionalidade geométrica $L$ chamada **autoindutância**. Sempre que a corrente tenta variar, a lei de Faraday gera uma força eletromotriz (fem) autoinduzida de reação $\mathcal{E}_L = -L\,dI/dt$ que se opõe à variação — conferindo à corrente uma espécie de inércia eletromagnética. Estabelecer uma corrente estacionária contra essa fem de reação exige trabalho externo, que é armazenado de forma reversível no campo magnético ao redor, com densidade de energia local $u_B = B^2/(2\mu_0)$.

## Autoindutância de um solenoide e fem de reação

Para um solenoide ideal longo de comprimento $\ell$, área de seção transversal $A$, número total de espiras $N$ (densidade de espiras $n = N/\ell$) e permeabilidade relativa do núcleo $\mu_r$, o campo uniforme $B = \mu_0\mu_r(N/\ell)I$ produz enlace de fluxo $N\Phi_B = N B A = (\mu_0\mu_r N^2 A/\ell)I$, resultando em
$$L = \frac{\mu_0 \mu_r N^2 A}{\ell}, \qquad \mathcal{E}_L = -L \frac{dI}{dt}.$$
Observe que $L$ varia quadraticamente com o número de espiras $N^2$ e depende puramente da geometria da bobina e da permeabilidade do núcleo, não da corrente.

## Energia magnética armazenada em um indutor e constante de tempo RL

Elevar a corrente através de um indutor $L$ de 0 até $I$ armazena energia magnética total
$$U_B = \frac{1}{2} L I^2.$$
Quando um indutor $L$ é ligado em série com uma resistência $R$ e uma fonte de corrente contínua $\mathcal{E}$, a corrente se aproxima do regime estacionário $\mathcal{E}/R$ exponencialmente com **constante de tempo RL** indutiva
$$\tau_L = \frac{L}{R}, \qquad I(t) = \frac{\mathcal{E}}{R}\bigl(1 - e^{-t/\tau_L}\bigr).$$
Aumentar a resistência *encurta* a constante de tempo RL (ao contrário dos circuitos RC, em que $\tau = RC$ cresce com $R$).

## Densidade de energia do campo magnético no vácuo e em núcleos lineares

Assim como a energia eletrostática reside no campo elétrico com $u_E = \frac{1}{2}\varepsilon_0 E^2$, a energia magnetostática é armazenada localmente onde quer que $\mathbf{B}$ exista, com densidade volumétrica de energia
$$u_B = \frac{B^2}{2\mu_0} \quad (\text{vácuo}), \qquad u_B = \frac{B^2}{2\mu_0\mu_r} = \frac{1}{2}\mathbf{B}\cdot\mathbf{H} \quad (\text{meio linear}).$$
Dentro de uma região de campo uniforme de volume $\mathcal{V}$, a energia magnética armazenada é $U_B = u_B \mathcal{V}$.

## Definição

A autoindutância $L = N\Phi_B / I$ tem unidade SI henry ($\text{H} = \text{Wb/A} = \text{V}\cdot\text{s/A} = \Omega\cdot\text{s}$, dimensão $\text{M}\cdot\text{L}^2\cdot\text{T}^{-2}\cdot\text{I}^{-2}$). A energia magnética $U_B$ tem unidade joule ($\text{J}$), a densidade de energia magnética $u_B$ tem unidade $\text{J/m}^3$ e a constante de tempo $\tau_L = L/R$ tem unidade segundo ($\text{s}$). Convenção de sinais: a queda de tensão em um indutor passivo no sentido da corrente $I$ é $V_L = +L\,dI/dt$, enquanto a fem de reação oposta é $\mathcal{E}_L = -L\,dI/dt$.

## Dedução

Para elevar a corrente $i(t)$ através de um indutor ideal $L$ contra sua fem de reação $\mathcal{E}_L = -L\,di/dt$, uma fonte externa deve fornecer potência instantânea $P = i(L\,di/dt)$. Integrando de $i = 0$ até a corrente final $I$, obtém-se
$$U_B = \int_0^I L i\,di = \frac{1}{2} L I^2.$$
Aplicando isso a um solenoide longo com núcleo de ar de volume $\mathcal{V} = A\ell$, em que $L = \mu_0 n^2 A\ell$ e $B = \mu_0 n I \implies I = B/(\mu_0 n)$:
$$U_B = \frac{1}{2}(\mu_0 n^2 A\ell)\left(\frac{B}{\mu_0 n}\right)^2 = \frac{B^2}{2\mu_0}(A\ell) \implies u_B = \frac{U_B}{\mathcal{V}} = \frac{B^2}{2\mu_0}.$$
No magnetostático geral, transformando $U_B = \frac{1}{2}\int \mathbf{J}\cdot\mathbf{A}\,d\tau$ usando $\mathbf{J} = (\nabla\times\mathbf{B})/\mu_0$ e integrando por partes, confirma-se $U_B = \int \frac{B^2}{2\mu_0}\,d\tau$ para qualquer distribuição de corrente localizada.

## Exemplo resolvido

Um solenoide com núcleo de ar de comprimento $\ell = 0,40\text{ m}$, área de seção transversal $A = 5,0 \times 10^{-3}\text{ m}^2$ e $N = 1000$ espiras conduz uma corrente estacionária $I = 4,0\text{ A}$. Calcule sua autoindutância $L$, sua energia magnética armazenada $U_B$ e o módulo da fem de reação se a corrente cair uniformemente até zero em $\Delta t = 0,020\text{ s}$.

1. Autoindutância ($\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$):
$$L = \frac{\mu_0 N^2 A}{\ell} = \frac{(4\pi \times 10^{-7})(10^6)(5,0 \times 10^{-3})}{0,40} = 5\pi \times 10^{-3}\text{ H} \approx 15,71\text{ mH}.$$
2. Energia magnética armazenada:
$$U_B = \frac{1}{2} L I^2 = \frac{1}{2}(0,015708\text{ H})(4,0\text{ A})^2 = 0,1257\text{ J} = 125,7\text{ mJ}.$$
3. Módulo da fem de reação ($|dI/dt| = 4,0 / 0,020 = 200\text{ A/s}$):
$$|\mathcal{E}_L| = L \left|\frac{dI}{dt}\right| = (0,015708\text{ H})(200\text{ A/s}) = 3,14\text{ V}.$$
Verificação de unidades: $(\text{H/m})\cdot\text{m}^2/\text{m} = \text{H}$, $\text{H}\cdot\text{A}^2 = \text{J}$ e $\text{H}\cdot(\text{A/s}) = \text{V}$.

## Casos limites e validade

- **Abertura abrupta da chave ($dI/dt \to -\infty$):** tentar interromper a corrente do indutor instantaneamente gera picos de tensão enormes ($-L\,dI/dt$) capazes de produzir arco elétrico nas chaves, a menos que um diodo de roda livre ou caminho de amortecimento conduza a corrente decrescente.
- **Limites de solenoide curto e efeito pelicular:** $L = \mu_0 N^2 A/\ell$ pressupõe $\ell \gg \sqrt{A}$ (franja de extremidade desprezível) e distribuição de corrente uniforme, estacionária ou de baixa frequência, ao longo da seção transversal do fio.

### Erro comum

Escalar a autoindutância do solenoide linearmente com $N$ em vez de $N^2$ (esquecendo que $N$ multiplica tanto o campo magnético $B \propto N$ quanto o enlace de fluxo $N\Phi_B$), ou escrever a constante de tempo RL como $R L$ por analogia com $R C$ em vez de $L/R$.

## Conceitos relacionados

Esta aula se baseia na lei de Faraday da indução eletromagnética e em Trabalho mecânico e o teorema trabalho-energia. Ela fornece a base para Indutância mútua e transformadores acoplados e Vetor de Poynting e balanço de energia eletromagnética.
