# Poço quadrado finito e paridade dos estados ligados

Potenciais confinantes reais — poços quânticos de semicondutores, potenciais nucleares e armadilhas ópticas — têm profundidade finita $V_0$ em vez de paredes infinitas. Reduzir as paredes de $\infty$ para $V_0$ altera o confinamento de três maneiras: as funções de onda vazam exponencialmente para dentro das barreiras classicamente proibidas ($|x| > a$), essa dispersão extra abaixa toda energia de estado ligado abaixo do nível do poço infinito e apenas um número finito de estados ligados cabe antes de $E$ entrar no contínuo de espalhamento.

## Paridade do poço simétrico e caudas evanescentes

Centrar o poço de largura $2a$ em $[-a, a]$ com $V(x) = -V_0$ no interior e 0 no exterior preserva a simetria de inversão $V(-x) = V(x)$. Estados ligados não degenerados alternam entre paridade par ($\cos(kx)$ no interior) e paridade ímpar ($\sin(kx)$ no interior), casadas suavemente com caudas $e^{-\kappa|x|}$ no exterior.

## Condições de quantização transcendentes

Definindo $z = ka$ e $z_0 = a\sqrt{2mV_0}/\hbar$ com $k = \sqrt{2m(E + V_0)}/\hbar$ e $\kappa = \sqrt{-2mE}/\hbar$, obtém-se $z^2 + (\kappa a)^2 = z_0^2$. A continuidade de $\psi$ e $\psi'$ em $x = a$ fornece $\tan z = \sqrt{(z_0/z)^2 - 1}$ (par) e $-\cot z = \sqrt{(z_0/z)^2 - 1}$ (ímpar).

## Contagem de estados ligados e profundidades limiar

Como $\tan z$ começa em 0 em $z = 0$ enquanto $\sqrt{(z_0/z)^2 - 1} \to +\infty$, pelo menos um estado ligado par SEMPRE existe para qualquer $z_0 > 0$. Cada vez que $z_0$ ultrapassa um múltiplo inteiro de $\pi/2$, outro estado ligado surge, dando a contagem total $N = \lceil 2z_0/\pi \rceil$ (para $2z_0/\pi$ não inteiro).

## Definição

Para $V(x) = -V_0 < 0$ em $|x| < a$ ($a > 0$, unidade $\mathrm{m}$) e 0 em $|x| > a$, os estados ligados obedecem $-V_0 < E < 0$ com $z_0 = a\sqrt{2mV_0}/\hbar$ (adimensional) e $z = ka \in (0, z_0)$ resolvendo
$$\tan z = \frac{\sqrt{z_0^2 - z^2}}{z} \quad (\text{par}), \qquad -\cot z = \frac{\sqrt{z_0^2 - z^2}}{z} \quad (\text{ímpar}),$$
com $E = -V_0(1 - z^2/z_0^2)$ ($\mathrm{J}$ ou $\mathrm{eV}$) e contagem de estados ligados $N = \lceil 2z_0/\pi \rceil$.

## Dedução

Para um estado par, tome $\psi = A\cos(kx)$ ($|x| < a$) e $\psi = C e^{-\kappa|x|}$ ($|x| > a$). Igualando $\psi$ e $\psi'$ em $x = a$, obtém-se $A\cos(ka) = C e^{-\kappa a}$ e $-kA\sin(ka) = -\kappa C e^{-\kappa a}$. Dividindo, eliminam-se $A, C$ para obter $k\tan(ka) = \kappa$. Substituindo $\kappa a = \sqrt{z_0^2 - z^2}$, obtém-se $\tan z = \sqrt{(z_0/z)^2 - 1}$. Repetindo com $\psi = B\sin(kx)$, obtém-se $-\cot z = \sqrt{(z_0/z)^2 - 1}$.

## Exemplo resolvido

Um poço finito simétrico tem $z_0 = 5,0$ e $V_0 = 25,0\,\mathrm{eV}$ com raiz fundamental $z_1 = 1,306$. Encontre a contagem de estados ligados $N$, a energia fundamental $E_1$ e $\kappa_1 a$.

1. Contagem: $2z_0/\pi = 10,0/3,1416 \approx 3,183 \implies N = \lceil 3,183 \rceil = 4$ estados ligados (2 pares e 2 ímpares).
2. Energia: $E_1 = -25,0(1 - 1,306^2/25,0) = -25,0 + 1,706 = -23,29\,\mathrm{eV}$. Verificação de unidade: razão adimensional vezes $\mathrm{eV}$ dá $\mathrm{eV}$.
3. Penetração: $\kappa_1 a = \sqrt{25,0 - 1,706} = \sqrt{23,294} \approx 4,83$.

## Casos limites e validade

Quando $V_0 \to \infty$ ($z_0 \to \infty$), as raízes se aproximam de $z = m\pi/2$ ($k(2a) = m\pi$), recuperando o poço infinito de largura $2a$ com penetração nula na barreira. Quando $z_0 \ll 1$, $\tan z \approx z$ dá $z_1 \approx z_0$ e energia de ligação $|E_1| \approx \frac{1}{2}m(2aV_0)^2/\hbar^2$ (limite do poço delta). Em poços esféricos 3D, porém, exige-se $z_0 > \pi/2$ para haver sequer um estado ligado.

### Erro comum

Estudantes frequentemente afirmam que um poço finito 1D raso contém zero estados ligados ou substituem $z_1 = \pi/2$ como se as paredes fossem rígidas. Todo poço finito atrativo 1D contém pelo menos um estado ligado par com $z_1 < \pi/2$.

## Conceitos relacionados

Esta aula se baseia em Poço quadrado infinito e energias quantizadas. Ela leva diretamente a Potenciais degrau, reflexão e transmissão, Poço e barreira de função delta e Tunelamento em poço duplo e desdobramento de níveis.
