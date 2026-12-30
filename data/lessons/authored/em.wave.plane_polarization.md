# Ondas eletromagnéticas planas e polarização

Ondas planas monocromáticas são os blocos de construção elementares da óptica clássica e da engenharia de rádio: qualquer feixe ou pulso eletromagnético localizado pode ser decomposto em uma superposição de ondas planas por análise de Fourier. Como as ondas eletromagnéticas no espaço livre são transversais, o vetor campo elétrico $\mathbf{E}$ tem duas direções de oscilação independentes no plano perpendicular ao vetor de onda de propagação $\mathbf{k}$. A curva geométrica traçada pela ponta de $\mathbf{E}$ em um ponto fixo do espaço define a **polarização** da onda — linear, circular ou elíptica. O controle da polarização está na base de telas LCD, óculos que reduzem o ofuscamento, antenas de satélite e isoladores ópticos.

## Fase da onda transversal, número de onda e direção de propagação

Uma onda plana monocromática com frequência angular $\omega$ e vetor de onda $\mathbf{k} = k\hat{\mathbf{k}}$ tem campos elétrico e magnético
$$\mathbf{E}(\mathbf{r}, t) = \operatorname{Re}\bigl(\tilde{\mathbf{E}}_0 e^{i(\mathbf{k}\cdot\mathbf{r} - \omega t)}\bigr), \qquad \mathbf{B}(\mathbf{r}, t) = \frac{1}{c}\,\hat{\mathbf{k}} \times \mathbf{E}(\mathbf{r}, t).$$
As superfícies de fase constante $\mathbf{k}\cdot\mathbf{r} - \omega t = \text{const}$ são planos infinitos que se deslocam ao longo de $+\hat{\mathbf{k}}$ com velocidade de fase $v_p = \omega/k = c$. Inverter o sinal na fase para $\mathbf{k}\cdot\mathbf{r} + \omega t$ inverte a propagação para $-\hat{\mathbf{k}}$.

## Lei de Malus para transmissão de luz linearmente polarizada

Quando luz linearmente polarizada de intensidade $I_0$ atravessa um polarizador linear ideal cujo eixo de transmissão forma ângulo $\theta$ com o campo elétrico incidente, apenas a componente paralela do campo $E_0\cos\theta$ sobrevive. Como a intensidade é proporcional a $E^2$, a intensidade transmitida obedece à **lei de Malus**:
$$I = I_0 \cos^2\theta.$$
Ao atravessar um polarizador ideal, a luz *não polarizada* tem média $\langle\cos^2\theta\rangle = \frac{1}{2}$, transmitindo $I_1 = \frac{1}{2}I_{\text{não pol}}$, independentemente da orientação do polarizador.

## Superposição de modos lineares ortogonais em polarização elíptica ou circular

Qualquer onda transversal que se propague ao longo de $+\hat{\mathbf{z}}$ se decompõe em duas componentes lineares ortogonais:
$$\mathbf{E}(z, t) = E_{0x}\cos(kz - \omega t)\,\hat{\mathbf{x}} + E_{0y}\cos(kz - \omega t + \delta)\,\hat{\mathbf{y}}.$$
- Se $\delta = 0$ ou $\pi$, a onda é **linearmente polarizada** com amplitude resultante $E_{\text{tot}} = \sqrt{E_{0x}^2 + E_{0y}^2}$ e intensidade $I = I_x + I_y$.
- Se $E_{0x} = E_{0y} = E_0$ e $\delta = \pm \pi/2$, a ponta de $\mathbf{E}$ traça uma circunferência de módulo constante $|\mathbf{E}| = E_0$ (**polarização circular**), com intensidade média total $I = E_0^2 / Z_0$ (o dobro de uma única componente linear de amplitude $E_0$).

## Definição

O vetor de onda $\mathbf{k}$ aponta na direção de propagação com módulo $k = 2\pi/\lambda$ (unidade SI $\text{rad/m}$, dimensão $\text{L}^{-1}$). A fase relativa $\delta$ entre componentes de polarização ortogonais é medida em radianos (adimensional). A irradiância transmitida $I$ tem unidade SI $\text{W/m}^2$. Convenção: a polarização é sempre definida pela orientação do vetor campo **elétrico** $\mathbf{E}$ (não de $\mathbf{B}$); a quiralidade circular à direita/esquerda especifica o sentido de rotação de $\mathbf{E}$ em um plano transversal fixo.

## Dedução

Substitua a proposta de onda plana complexa $\mathbf{E} = \tilde{\mathbf{E}}_0 e^{i(\mathbf{k}\cdot\mathbf{r} - \omega t)}$ e $\mathbf{B} = \tilde{\mathbf{B}}_0 e^{i(\mathbf{k}\cdot\mathbf{r} - \omega t)}$ nas equações de Maxwell no vácuo, o que substitui $\nabla \to i\mathbf{k}$ e $\partial/\partial t \to -i\omega$:
1. $\nabla\cdot\mathbf{E} = 0 \implies i\mathbf{k}\cdot\tilde{\mathbf{E}}_0 = 0 \implies \tilde{\mathbf{E}}_0 \perp \mathbf{k}$.
2. $\nabla\cdot\mathbf{B} = 0 \implies i\mathbf{k}\cdot\tilde{\mathbf{B}}_0 = 0 \implies \tilde{\mathbf{B}}_0 \perp \mathbf{k}$.
3. $\nabla\times\mathbf{E} = -\partial\mathbf{B}/\partial t \implies i\mathbf{k}\times\tilde{\mathbf{E}}_0 = i\omega\tilde{\mathbf{B}}_0 \implies \tilde{\mathbf{B}}_0 = \frac{1}{\omega}\mathbf{k}\times\tilde{\mathbf{E}}_0 = \frac{1}{c}\hat{\mathbf{k}}\times\tilde{\mathbf{E}}_0$.
Ao atravessar um polarizador com eixo de transmissão unitário $\hat{\mathbf{u}}$, um campo linearmente polarizado $\mathbf{E}_0$ é projetado em $\mathbf{E}_t = (\mathbf{E}_0\cdot\hat{\mathbf{u}})\hat{\mathbf{u}}$, de modo que $I_t / I_0 = |\mathbf{E}_t|^2 / |\mathbf{E}_0|^2 = \cos^2\theta$ (lei de Malus).

## Exemplo resolvido

Luz não polarizada de intensidade $I_0 = 80\text{ W/m}^2$ atravessa sequencialmente três polarizadores lineares ideais: o primeiro é vertical ($0^\circ$), o segundo está orientado a $30^\circ$ da vertical e o terceiro é horizontal ($90^\circ$, formando $60^\circ$ com o segundo). Determine a intensidade transmitida após cada polarizador.

1. Após o polarizador 1 (a luz não polarizada perde metade):
<!-- verify: subscripted intensities I_0 and I_1 collapse to one symbol in the scalar parser; manual arithmetic gives 40 W/m^2 -->
$$I_1 = \frac{1}{2} I_0 = \frac{1}{2}(80\text{ W/m}^2) = 40\text{ W/m}^2.$$
2. Após o polarizador 2 ($\theta_{12} = 30^\circ$, $\cos^2 30^\circ = 3/4 = 0,75$):
$$I_2 = I_1 \cos^2 30^\circ = 40(0,75) = 30\text{ W/m}^2.$$
3. Após o polarizador 3 ($\theta_{23} = 90^\circ - 30^\circ = 60^\circ$, $\cos^2 60^\circ = 1/4 = 0,25$):
$$I_3 = I_2 \cos^2 60^\circ = 30(0,25) = 7,5\text{ W/m}^2.$$
Verificação de unidades: $\cos^2\theta$ é adimensional, então $I_3$ permanece em $\text{W/m}^2$. Sem o polarizador 2, os polarizadores cruzados 1 e 3 transmitiriam $0\text{ W/m}^2$; inserir a lâmina a $30^\circ$ gira o estado de polarização e deixa passar $7,5\text{ W/m}^2$.

## Casos limites e validade

- **Idealização de energia infinita:** uma onda plana verdadeiramente infinita carrega potência total infinita através de uma seção transversal infinita; feixes de laser reais aproximam ondas planas localmente em larguras muito maiores que $\lambda$ e distâncias menores que seu alcance de Rayleigh.
- **Exceções em guias de onda e plasmas:** dentro de guias de onda metálicos ocos ou plasmas ionizados, os modos eletromagnéticos adquirem componentes longitudinais de campo ($E_z$ ou $B_z \neq 0$) e deixam de ser estritamente ondas planas TEM.

### Erro comum

Usar $\cos\theta$ em vez de $\cos^2\theta$ na lei de Malus (confundir a atenuação da amplitude do campo com a atenuação da intensidade), ou medir o ângulo do terceiro polarizador em relação ao *primeiro* polarizador em vez do eixo de transmissão do polarizador *precedente*.

## Conceitos relacionados

Esta aula se apoia em Equação da onda eletromagnética no vácuo e Forma exponencial dos números complexos (fórmula de Euler). Ela fornece a base para Reflexão, refração e equações de Fresnel, Ondas eletromagnéticas em condutores e profundidade pelicular e Coerência e interferência de Young em fenda dupla.
