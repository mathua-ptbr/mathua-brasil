# Condições de contorno eletrostáticas entre dielétricos

Sempre que um campo eletrostático atravessa a interface entre dois materiais isolantes diferentes, a mudança abrupta na permissividade produz cargas superficiais ligadas que fazem as linhas de campo elétrico se inclinarem e mudarem de magnitude. Aplicando as formas integrais de $\nabla \cdot \mathbf{D} = \rho_f$ e $\nabla \times \mathbf{E} = \mathbf{0}$ a caixas de pílula e laços infinitesimais que atravessam a interface, obtêm-se condições de salto exatas que ligam as componentes normal e tangencial em ambos os lados. Essas condições de contorno eletrostáticas governam capacitores compostos, isolamento de cabos de alta tensão e a física da reflexão de ondas ópticas em incidência normal.

## Salto do deslocamento normal através de uma interface carregada

Através de uma fronteira que separa o meio 1 (permissividade $\varepsilon_1 = \kappa_1\varepsilon_0$) e o meio 2 (permissividade $\varepsilon_2 = \kappa_2\varepsilon_0$) com normal unitária $\hat{\mathbf{n}}$ apontando do meio 1 para o meio 2, a componente normal de $\mathbf{D}$ salta por qualquer densidade de carga superficial livre $\sigma_f$ colocada na interface:
$$D_{2\perp} - D_{1\perp} = \sigma_f \implies \varepsilon_2 E_{2\perp} - \varepsilon_1 E_{1\perp} = \sigma_f.$$
Em uma interface dielétrica livre de cargas ($\sigma_f = 0$), $D_\perp$ é contínuo: $\kappa_1 E_{1\perp} = \kappa_2 E_{2\perp}$, de modo que o campo elétrico normal é mais fraco no meio de maior $\kappa$.

## Continuidade do campo tangencial através de uma fronteira dielétrica

Como os campos elétricos estáticos são conservativos ($\oint \mathbf{E}\cdot d\mathbf{l} = 0$), a componente de $\mathbf{E}$ paralela a qualquer interface é sempre contínua, mesmo quando há carga superficial livre presente:
$$\mathbf{E}_{2\parallel} = \mathbf{E}_{1\parallel}.$$
Para dielétricos lineares, isso força o campo de deslocamento tangencial a saltar em proporção à permissividade:
$$\frac{D_{2\parallel}}{\kappa_2} = \frac{D_{1\parallel}}{\kappa_1} \implies D_{2\parallel} = \frac{\kappa_2}{\kappa_1} D_{1\parallel}.$$

## Refração das linhas de campo eletrostático em uma interface

Sejam $\theta_1$ e $\theta_2$ os ângulos que $\mathbf{E}_1$ e $\mathbf{E}_2$ formam com a normal à interface $\hat{\mathbf{n}}$ através de uma fronteira livre de cargas ($\sigma_f = 0$). Escrevendo $\tan\theta_i = E_{i\parallel}/E_{i\perp}$ e combinando $E_{2\parallel} = E_{1\parallel}$ com $\kappa_2 E_{2\perp} = \kappa_1 E_{1\perp}$, obtém-se a lei eletrostática da refração das linhas de campo:
$$\frac{\tan\theta_2}{\tan\theta_1} = \frac{\kappa_2}{\kappa_1}.$$
Ao entrar em um dielétrico de maior permissividade ($\kappa_2 > \kappa_1$), as linhas de campo elétrico se inclinam *para longe* da normal, em direção ao plano da interface.

## Definição

Em uma interface $S$ que separa a região 1 e a região 2 com normal unitária $\hat{\mathbf{n}}$ dirigida da região 1 para a região 2, qualquer campo vetorial $\mathbf{F}$ se decompõe em componente normal escalar $F_\perp = \mathbf{F}\cdot\hat{\mathbf{n}}$ e vetor tangencial $\mathbf{F}_\parallel = \mathbf{F} - F_\perp \hat{\mathbf{n}}$. As condições de contorno eletrostáticas são $D_{2\perp} - D_{1\perp} = \sigma_f$ (unidades $\text{C/m}^2$) e $\mathbf{E}_{2\parallel} - \mathbf{E}_{1\parallel} = \mathbf{0}$ (unidades $\text{V/m}$), enquanto o próprio potencial é contínuo ($V_2 = V_1$) sempre que não existe camada de dipolos em $S$.

## Dedução

1. **Condição normal:** Construa uma pequena caixa de pílula gaussiana de área de face $\Delta A$ e espessura $h \to 0$ atravessando $S$, com a face superior no meio 2 e a face inferior no meio 1. Quando $h \to 0$, o fluxo pelas paredes laterais se anula e a carga livre encerrada é $\sigma_f \Delta A$. A lei de Gauss $\oint \mathbf{D}\cdot d\mathbf{A} = Q_{f,\text{enc}}$ fornece $(D_{2\perp} - D_{1\perp})\Delta A = \sigma_f \Delta A$, logo $D_{2\perp} - D_{1\perp} = \sigma_f$.
2. **Condição tangencial:** Construa um laço retangular estreito de comprimento $L$ paralelo a $S$ e altura $h \to 0$ atravessando $S$. Quando $h \to 0$, os segmentos curtos perpendiculares a $S$ contribuem de forma desprezível. Aplicando $\oint \mathbf{E}\cdot d\mathbf{l} = 0$, obtém-se $(E_{2\parallel} - E_{1\parallel})L = 0$, logo $\mathbf{E}_{2\parallel} = \mathbf{E}_{1\parallel}$.

## Exemplo resolvido

Um campo elétrico no meio 1 ($\kappa_1 = 2,0$) aproxima-se de uma interface plana livre de cargas com o meio 2 ($\kappa_2 = 6,0$) com componentes $E_{1\perp} = 18\text{ kV/m}$ e $E_{1\parallel} = 8\text{ kV/m}$. Encontre $E_{2\perp}$, $E_{2\parallel}$ e a magnitude $E_2$ no meio 2.

1. Componente normal ($\sigma_f = 0 \implies \kappa_2 E_{2\perp} = \kappa_1 E_{1\perp}$):
$$E_{2\perp} = \frac{\kappa_1}{\kappa_2} E_{1\perp} = \frac{2,0}{6,0}(18\text{ kV/m}) = 6,0\text{ kV/m}.$$
2. Componente tangencial (sempre contínua):
$$E_{2\parallel} = E_{1\parallel} = 8,0\text{ kV/m}.$$
3. Magnitude resultante no meio 2:
$$E_2 = \sqrt{E_{2\perp}^2 + E_{2\parallel}^2} = \sqrt{6,0^2 + 8,0^2} = \sqrt{36 + 64} = 10,0\text{ kV/m}.$$
Verificação de unidades: $\kappa_1/\kappa_2$ é adimensional, então $E_2$ mantém unidades de $\text{kV/m}$. Observe que $\tan\theta_1 = 8/18 = 4/9$, enquanto $\tan\theta_2 = 8/6 = 4/3 = 3\tan\theta_1 = (\kappa_2/\kappa_1)\tan\theta_1$.

## Casos limites e validade

- **Limite de condutor ($\kappa_2 \to \infty$):** $E_{2\perp} \to 0$ e o campo tangencial se anula no interior de um condutor ideal, forçando as linhas de campo externas a encontrar a fronteira em $\theta_1 = 0^\circ$ (puramente normal).
- **Limite de meios iguais ($\kappa_2 = \kappa_1, \sigma_f = 0$):** Tanto $E_\perp$ quanto $E_\parallel$ são contínuos e $\theta_2 = \theta_1$, de modo que as linhas de campo passam sem desvio.
- **Regime variável no tempo:** O campo tangencial $\mathbf{E}_\parallel$ permanece contínuo mesmo na eletrodinâmica completa, porque a área de um laço de altura desprezível encerra fluxo magnético variável nulo.

### Erro comum

Confundir qual campo é contínuo na direção normal versus tangencial (usar $E_{2\perp} = E_{1\perp}$ em vez de $D_{2\perp} = D_{1\perp}$), ou aplicar equivocadamente a lei dos senos de Snell ($\sin\theta_2/\sin\theta_1$) em vez da lei de refração das tangentes ($\tan\theta_2/\tan\theta_1 = \kappa_2/\kappa_1$) às linhas de campo estático.

## Conceitos relacionados

Esta aula se baseia em Deslocamento elétrico D e dielétricos lineares e em O rotacional de um campo plano. Ela fornece a base para Reflexão, refração e equações de Fresnel.
