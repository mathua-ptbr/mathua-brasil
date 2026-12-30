# Perturbações dependentes do tempo e a regra de ouro de Fermi

Hamiltonianas estacionárias nunca induzem transições entre autoestados de energia. Transições quânticas reais — absorção de laser, emissão estimulada, decaimento beta e fotoionização — são governadas por perturbações dependentes do tempo $\hat{H}'(t)$. A teoria de perturbação dependente do tempo em primeira ordem mostra como um estímulo oscilante entra em ressonância em $\hbar\omega = E_f - E_i$; integrando sobre uma banda contínua de estados finais obtém-se a regra de ouro de Enrico Fermi, uma taxa de transição constante $W_{i\to f} = \frac{2\pi}{\hbar}|V_{fi}|^2\rho(E_f)$ que governa tempos de vida e seções de choque em toda a física atômica, nuclear e do estado sólido.

## Probabilidade de transição em primeira ordem e pico de ressonância em sinc

Para um estímulo harmônico fraco $\hat{H}'(t) = 2\hat{V}\cos(\omega t)$ ligado em $t = 0$, a probabilidade de absorção em primeira ordem para o estado discreto $|f\rangle$ é $P_{i\to f}(t) = \frac{4|V_{fi}|^2}{\hbar^2}\frac{\sin^2[(\omega_{fi} - \omega)t/2]}{(\omega_{fi} - \omega)^2}$ ($\omega_{fi} = (E_f - E_i)/\hbar$). Em ressonância exata ($\omega = \omega_{fi}$), $P_{i\to f}(t) = |V_{fi}|^2 t^2/\hbar^2$ ($P \ll 1$).

## A regra de ouro de Fermi para estados finais contínuos

Quando os estados finais formam um contínuo com densidade de estados $\rho(E_f)$ (estados por unidade de energia), a integração do pico estreitante de sinc ao quadrado fornece um crescimento linear da probabilidade $P(t) = W_{i\to f}\,t$ com taxa constante $W_{i\to f} = \frac{2\pi}{\hbar}|V_{fi}|^2\rho(E_f)$ conservando $E_f = E_i \pm \hbar\omega$.

## Tempos de vida de decaimento, razões de ramificação e regras de seleção

Em canais de decaimento contínuos independentes $k$, a taxa de decaimento total é $\Gamma_{\text{tot}} = \sum_k W_{i\to k}$, dando o tempo de vida $\tau = 1/\Gamma_{\text{tot}}$, a largura de linha natural $\Delta E = \hbar\Gamma_{\text{tot}}$ e a razão de ramificação $B_k = W_{i\to k}/\Gamma_{\text{tot}}$. Zeros impostos por simetria $V_{fi} = 0$ fornecem regras de seleção em primeira ordem.

## Definição

Com energias não perturbadas $E_n$, $\omega_{fi} = (E_f - E_i)/\hbar$ ($\mathrm{rad/s}$), elemento de matriz $V_{fi} = \langle f|\hat{V}|i\rangle$ ($\mathrm{J}$ ou $\mathrm{eV}$) e densidade de estados final $\rho(E_f)$ ($\mathrm{J^{-1}}$ ou $\mathrm{eV^{-1}}$):
$$P_{\text{res}}(t) = \frac{|V_{fi}|^2 t^2}{\hbar^2}, \qquad W_{i\to f} = \frac{2\pi}{\hbar}|V_{fi}|^2\rho(E_f) \quad (\mathrm{s^{-1}}), \qquad \tau = \frac{1}{\Gamma_{\text{tot}}}, \qquad \Delta E = \hbar\Gamma_{\text{tot}}.$$

## Dedução

Na representação de interação ($c_n(0) = \delta_{ni}$), a iteração em primeira ordem para um degrau constante $\hat{H}' = \hat{V}$ ($t \ge 0$) dá $c_f^{(1)}(t) = \frac{V_{fi}}{i\hbar}\int_0^t e^{i\omega_{fi}t'}\,\mathrm{d}t'$ e $P_{i\to f}(t) = \frac{4|V_{fi}|^2}{\hbar^2}\frac{\sin^2(\omega_{fi} t/2)}{\omega_{fi}^2}$. Integrando sobre o contínuo $\int\rho(E_f)\,\mathrm{d}E_f$ com $u = (E_f - E_i)t/(2\hbar)$ e $\int_{-\infty}^\infty (\sin^2 u/u^2)\,\mathrm{d}u = \pi$ obtém-se $P_{\text{tot}}(t) = \frac{2\pi}{\hbar}|V_{fi}|^2\rho(E_i)t \implies W_{i\to f} = \frac{2\pi}{\hbar}|V_{fi}|^2\rho(E_f)$.

## Exemplo resolvido

Um defeito acopla-se a um contínuo com $|V_{fi}| = 2.0 \times 10^{-3}\,\mathrm{eV}$ e $\rho(E_f) = 500\,\mathrm{eV^{-1}}$ ($2\pi/\hbar \approx 9.55 \times 10^{15}\,\mathrm{eV^{-1} s^{-1}}$). Encontre $W_{i\to f}$, $\tau$ e a largura de linha $\Gamma = \hbar W_{i\to f}$.

1. Taxa: $W_{i\to f} = (9.55 \times 10^{15})(4.0 \times 10^{-6})(500) = 1.91 \times 10^{13}\,\mathrm{s^{-1}}$; tempo de vida $\tau = 1/W_{i\to f} \approx 52.4\,\mathrm{fs}$.
2. Largura de linha: $\Gamma = 2\pi(4.0 \times 10^{-6})(500) \approx 12.57\,\mathrm{meV}$.

## Casos limites e validade

A regra de ouro de Fermi vale na janela $\hbar/\Delta E_{\text{band}} \ll t \ll 1/W_{i\to f}$: tempo longo o suficiente para que a conservação de energia se torne nítida, mas curto o suficiente para que o esgotamento do estado inicial permaneça desprezível. Acoplar dois níveis discretos isolados em ressonância produz oscilações de Rabi reversíveis $P(t) = \sin^2(|V_{fi}|t/\hbar)$ em vez de decaimento exponencial.

### Erro comum

Os estudantes frequentemente omitem o quadrado de $|V_{fi}|$ (escrevendo $W \propto |V_{fi}|$) ou confundem o crescimento quadrático discreto $P \propto t^2$ com a taxa linear do contínuo $P = Wt$. Dobrar a amplitude da perturbação quadruplica a taxa de transição.

## Conceitos relacionados

Esta aula baseia-se em Evolução temporal unitária e representação de Heisenberg e Densidade de estados quântica no espaço de momento.
