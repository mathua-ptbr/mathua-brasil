# Corrente de deslocamento de Maxwell

Antes de Maxwell, a lei circuital de Ampère $\nabla\times\mathbf{B} = \mu_0\mathbf{J}$ sofria uma contradição matemática fatal sempre que a carga se acumulava ao longo do tempo — por exemplo, nas placas de um capacitor em processo de carga. Tomar o divergente da lei de Ampère forçava $\nabla\cdot\mathbf{J} = 0$, violando a conservação de carga $\nabla\cdot\mathbf{J} = -\partial\rho/\partial t$. Maxwell resolveu esse paradoxo adicionando o termo da **corrente de deslocamento** $\varepsilon_0\,\partial\mathbf{E}/\partial t$, provando que um campo elétrico variável cria um campo magnético rotacional mesmo através do vácuo vazio, com zero cargas em movimento. Essa única adição teórica completou as equações de Maxwell e previu ondas eletromagnéticas autossustentáveis viajando à velocidade da luz.

## Densidade de corrente de deslocamento a partir de um campo elétrico variável

No vácuo, um campo elétrico variável no tempo $\mathbf{E}(\mathbf{r}, t)$ atua como uma **densidade de corrente de deslocamento** efetiva
$$\mathbf{J}_d = \varepsilon_0 \frac{\partial \mathbf{E}}{\partial t}.$$
Em um dielétrico linear de permissividade $\varepsilon = \kappa\varepsilon_0$, $\mathbf{J}_d = \partial\mathbf{D}/\partial t = \varepsilon\,\partial\mathbf{E}/\partial t$. Embora nenhuma carga física atravesse o vácuo, $\mathbf{J}_d$ tem exatamente unidades de densidade de corrente ($\text{A/m}^2$) e gera campos magnéticos de forma idêntica à densidade de corrente de condução $\mathbf{J}$.

## Corrente de deslocamento total dentro de um capacitor em carga

Integrando $\mathbf{J}_d$ ao longo de uma superfície aberta $S$ obtém-se a corrente de deslocamento total
$$I_d = \int_S \mathbf{J}_d \cdot d\mathbf{A} = \varepsilon_0 \frac{d\Phi_E}{dt}.$$
Entre as placas paralelas de um capacitor ideal no vácuo, de capacitância $C$, carregando com corrente no fio $I(t) = dQ/dt$, o fluxo elétrico é $\Phi_E = E A = Q/\varepsilon_0$, logo
$$I_d = \varepsilon_0 \frac{d}{dt}\left(\frac{Q}{\varepsilon_0}\right) = \frac{dQ}{dt} = C\frac{dV}{dt} = I(t).$$
Assim, a corrente total $I + I_d$ é contínua em todo o circuito, preenchendo a lacuna do vácuo de forma perfeita.

## Campo magnético induzido dentro de um capacitor circular em carga

Entre duas placas paralelas circulares de raio $R$ conduzindo uma corrente de carga uniforme $I$ (e $dE/dt = I/(\varepsilon_0 \pi R^2)$ uniforme), aplicando a lei de Ampère-Maxwell $\oint \mathbf{B}\cdot d\mathbf{l} = \mu_0 I_{d,\text{enc}}$ a um círculo concêntrico de raio $r \le R$ encerra-se $I_{d,\text{enc}} = I(r^2/R^2)$, resultando em
$$B(r) = \frac{\mu_0 I r}{2\pi R^2} = \frac{1}{2}\mu_0 \varepsilon_0 r \frac{dE}{dt} \qquad (r \le R).$$
Fora da lacuna ($r > R$, desprezando efeitos de borda), $I_{d,\text{enc}} = I$ e $B(r) = \mu_0 I / (2\pi r)$, coincidindo com o campo ao redor do fio de conexão.

## Definição

A densidade de corrente de deslocamento no vácuo é $\mathbf{J}_d = \varepsilon_0\,\partial\mathbf{E}/\partial t$ (unidade SI $\text{A/m}^2$, dimensão $\text{I}\cdot\text{L}^{-2}$); a corrente de deslocamento total através da superfície $S$ é $I_d = \varepsilon_0\,d\Phi_E/dt$ (unidade SI $\text{A}$). A **lei de Ampère-Maxwell** completa é
$$\nabla \times \mathbf{B} = \mu_0 \mathbf{J} + \mu_0\varepsilon_0 \frac{\partial\mathbf{E}}{\partial t}, \qquad \oint_C \mathbf{B}\cdot d\mathbf{l} = \mu_0\left(I_{\text{enc}} + \varepsilon_0 \frac{d\Phi_E}{dt}\right).$$
A orientação usa a regra da mão direita relacionando o percurso do laço $d\mathbf{l}$ à normal da superfície $d\mathbf{A}$.

## Dedução

Tome o divergente da lei de Ampère magnetostática $\nabla\times\mathbf{B} = \mu_0\mathbf{J}$. Como o divergente de qualquer rotacional se anula identicamente, $\nabla\cdot(\nabla\times\mathbf{B}) = 0$, exigindo $\nabla\cdot\mathbf{J} = 0$, o que contradiz a equação da continuidade $\nabla\cdot\mathbf{J} + \partial\rho/\partial t = 0$ sempre que $\partial\rho/\partial t \neq 0$. Substitua a lei de Gauss $\rho = \varepsilon_0\nabla\cdot\mathbf{E}$ na continuidade:
$$\nabla\cdot\mathbf{J} + \frac{\partial}{\partial t}(\varepsilon_0 \nabla\cdot\mathbf{E}) = \nabla\cdot\left(\mathbf{J} + \varepsilon_0 \frac{\partial\mathbf{E}}{\partial t}\right) = 0.$$
Substituindo $\mathbf{J}$ pela densidade de corrente total livre de divergente $\mathbf{J}_{\text{tot}} = \mathbf{J} + \varepsilon_0\,\partial\mathbf{E}/\partial t$ restaura-se a consistência matemática exata: $\nabla\times\mathbf{B} = \mu_0\mathbf{J} + \mu_0\varepsilon_0\,\partial\mathbf{E}/\partial t$.

## Exemplo resolvido

Um capacitor de placas paralelas circulares no vácuo, com raio da placa $R = 0{,}10\text{ m}$, carrega a uma taxa constante $I = 5{,}0\text{ A}$. Calcule a densidade de corrente de deslocamento $J_d$, a taxa de variação $dE/dt$ entre as placas e o módulo do campo magnético induzido $B$ a uma distância radial $r = 0{,}060\text{ m}$ dentro da lacuna.

1. Área da placa: $A = \pi R^2 = \pi(0{,}10)^2 = 0{,}01\pi \approx 0{,}031416\text{ m}^2$.
2. Densidade de corrente de deslocamento: $J_d = I/A = 5{,}0 / 0{,}031416 \approx 159{,}15\text{ A/m}^2$.
3. Taxa de variação do campo elétrico ($\varepsilon_0 = 8{,}854 \times 10^{-12}\text{ F/m}$):
$$\frac{dE}{dt} = \frac{J_d}{\varepsilon_0} = \frac{159{,}15}{8{,}854 \times 10^{-12}} \approx 1{,}798 \times 10^{13}\text{ V/(m}\cdot\text{s)}.$$
4. Campo magnético em $r = 0{,}060\text{ m}$:
$$B(0{,}060) = \frac{\mu_0 I r}{2\pi R^2} = \frac{(4\pi \times 10^{-7})(5{,}0)(0{,}060)}{2\pi(0{,}010)} = 6{,}0 \times 10^{-6}\text{ T} = 6{,}0\,\mu\text{T}.$$
Verificação de unidades: $(\text{C}^2/(\text{N}\cdot\text{m}^2))\cdot(\text{N}/(\text{C}\cdot\text{s})) = \text{C}/(\text{m}^2\cdot\text{s}) = \text{A/m}^2$, e $(\text{T}\cdot\text{m/A})\cdot\text{A}\cdot\text{m}/\text{m}^2 = \text{T}$.

## Casos limites e validade

- **Limite de regime permanente CC ($\partial\mathbf{E}/\partial t \to \mathbf{0}$):** $J_d \to 0$ e a lei de Ampère-Maxwell se reduz exatamente à lei de Ampère magnetostática.
- **Transição em altas frequências em condutores:** Em um material de condutividade $\sigma$ e permissividade $\varepsilon$ excitado à frequência angular $\omega$, a razão entre corrente de deslocamento e corrente de condução é $|J_d/J_c| = \omega\varepsilon/\sigma$. Bons metais têm $\omega\varepsilon/\sigma \ll 1$ até frequências ópticas, enquanto dielétricos satisfazem $\omega\varepsilon/\sigma \gg 1$.

### Erro comum

Pensar que a corrente de deslocamento é um fluxo real de elétrons saltando através da lacuna de ar entre as placas do capacitor, ou usar $B = \mu_0 I/(2\pi r)$ em vez de $B = \mu_0 I r/(2\pi R^2)$ em pontos $r < R$ dentro da lacuna do capacitor circular.

## Conceitos relacionados

Esta aula se baseia na lei circuital de Ampère e no rotacional magnetostático, bem como na densidade de corrente elétrica e na continuidade de carga. Ela fornece a base para as equações de Maxwell na forma diferencial.
