# Magnetização e correntes ligadas

Toda matéria contém dipolos magnéticos microscópicos originados do spin do elétron e do momento angular orbital. Quando esses dipolos se alinham parcialmente no interior de um material, o meio adquire um vetor de magnetização macroscópica $\mathbf{M}(\mathbf{r})$, definido como o momento de dipolo magnético por unidade de volume. Paralelamente à polarização dielétrica e às cargas ligadas, o campo magnético macroscópico criado por um objeto magnetizado é idêntico ao campo no vácuo gerado por duas correntes estacionárias efetivas: uma densidade de corrente superficial ligada $\mathbf{K}_b$ que circula ao longo da fronteira exterior e uma densidade de corrente volumétrica ligada $\mathbf{J}_b$ onde quer que espiras microscópicas adjacentes não se cancelem no interior.

## Densidade de corrente superficial ligada a partir da magnetização

Na superfície externa de um corpo magnetizado com versor normal exterior $\hat{\mathbf{n}}$, as bordas não compensadas das espiras de corrente atômica microscópica produzem uma densidade de corrente superficial ligada (corrente por unidade de largura perpendicular):
$$\mathbf{K}_b = \mathbf{M} \times \hat{\mathbf{n}}.$$
Para um cilindro de raio $R$ uniformemente magnetizado ao longo de seu eixo ($\mathbf{M} = M_0\hat{\mathbf{z}}$), a parede lateral tem $\hat{\mathbf{n}} = \hat{\mathbf{s}}$, resultando em uma corrente superficial azimutal $\mathbf{K}_b = M_0(\hat{\mathbf{z}}\times\hat{\mathbf{s}}) = M_0\hat{\boldsymbol{\phi}}$ — idêntica a um solenoide ideal com $n I = M_0$!

## Densidade de corrente volumétrica ligada a partir do rotacional da magnetização

Sempre que $\mathbf{M}(\mathbf{r})$ varia espacialmente no interior de um material, espiras de corrente microscópica vizinhas carregam intensidades diferentes e deixam uma densidade de corrente volumétrica ligada macroscópica resultante:
$$\mathbf{J}_b = \nabla \times \mathbf{M}.$$
No interior de qualquer ímã permanente uniformemente magnetizado ($\mathbf{M} = \text{const}$), $\mathbf{J}_b = \mathbf{0}$ em todo o volume e o campo magnético inteiro surge da corrente superficial ligada $\mathbf{K}_b$.

## Momento de dipolo magnético total de um cilindro uniformemente magnetizado

Um cilindro uniformemente magnetizado de raio $R$, comprimento $L$ e magnetização axial $M_0$ tem volume $\mathcal{V} = \pi R^2 L$ e momento de dipolo magnético total
$$m_{\text{tot}} = M_0 \mathcal{V} = M_0 \pi R^2 L.$$
Equivalentemente, a corrente superficial $K_b = M_0$ transporta uma corrente circulante total $I_b = K_b L = M_0 L$ em torno da área $\pi R^2$, reproduzindo $m_{\text{tot}} = I_b A = M_0 \pi R^2 L$. No interior de uma barra muito longa uniformemente magnetizada ($L \gg R$), o campo interno corresponde ao de um solenoide: $B = \mu_0 K_b = \mu_0 M_0$.

## Definição

A magnetização $\mathbf{M}(\mathbf{r}) = d\mathbf{m}/d\tau$ é o momento de dipolo magnético por unidade de volume, com unidade SI ampère por metro ($\text{A/m}$, dimensão $\text{I}\cdot\text{L}^{-1}$). A densidade de corrente superficial ligada $\mathbf{K}_b = \mathbf{M}\times\hat{\mathbf{n}}$ também tem unidade SI $\text{A/m}$, enquanto a densidade de corrente volumétrica ligada $\mathbf{J}_b = \nabla\times\mathbf{M}$ tem unidade SI $\text{A/m}^2$ ($\text{I}\cdot\text{L}^{-2}$). A convenção de orientação usa a normal exterior $\hat{\mathbf{n}}$ do corpo magnetizado para o espaço ao redor e o produto vetorial com a regra da mão direita.

## Dedução

Cada volume infinitesimal $d\tau'$ no interior do corpo magnetizado $\mathcal{V}$ atua como um dipolo magnético $d\mathbf{m} = \mathbf{M}(\mathbf{r}')\,d\tau'$, contribuindo para o potencial vetor no ponto de campo $\mathbf{r}$:
$$\mathbf{A}(\mathbf{r}) = \frac{\mu_0}{4\pi}\int_{\mathcal{V}} \frac{\mathbf{M}(\mathbf{r}') \times \hat{\boldsymbol{\mathcal{R}}}}{\mathcal{R}^2}\,d\tau' = \frac{\mu_0}{4\pi}\int_{\mathcal{V}} \mathbf{M}(\mathbf{r}') \times \nabla'\left(\frac{1}{\mathcal{R}}\right)d\tau'.$$
Usando a identidade vetorial $\nabla'\times(\mathbf{M}/\mathcal{R}) = (\nabla'\times\mathbf{M})/\mathcal{R} - \mathbf{M}\times\nabla'(1/\mathcal{R})$ e o corolário do teorema do rotacional $\int_{\mathcal{V}} (\nabla'\times\mathbf{F})\,d\tau' = -\oint_{\partial\mathcal{V}} (\mathbf{F}\times d\mathbf{A}')$, separamos as partes volumétrica e superficial:
$$\mathbf{A}(\mathbf{r}) = \frac{\mu_0}{4\pi}\int_{\mathcal{V}} \frac{\nabla'\times\mathbf{M}(\mathbf{r}')}{\mathcal{R}}\,d\tau' + \frac{\mu_0}{4\pi}\oint_{\partial\mathcal{V}} \frac{\mathbf{M}(\mathbf{r}')\times\hat{\mathbf{n}}'}{\mathcal{R}}\,dA'.$$
Comparando com o potencial vetor no vácuo de correntes volumétricas e superficiais, identificamos diretamente $\mathbf{J}_b = \nabla\times\mathbf{M}$ e $\mathbf{K}_b = \mathbf{M}\times\hat{\mathbf{n}}$.

## Exemplo resolvido

Uma barra cilíndrica longa de raio $R = 0{,}050\text{ m}$ ao longo do eixo $z$ carrega magnetização azimutal não uniforme $\mathbf{M}(s) = k s^2 \hat{\boldsymbol{\phi}}$ com $k = 4000\text{ A/m}^3$. Calcule a densidade de corrente volumétrica ligada $\mathbf{J}_b$ em $s = 0{,}040\text{ m}$ e a densidade de corrente superficial ligada $\mathbf{K}_b$ na parede externa $s = R$.

1. O rotacional em coordenadas cilíndricas de $\mathbf{M} = M_\phi(s)\hat{\boldsymbol{\phi}}$ fornece apenas uma componente $z$:
$$J_{b,z}(s) = \frac{1}{s}\frac{d(s M_\phi)}{ds} = \frac{1}{s}\frac{d(k s^3)}{ds} = 3 k s.$$
Em $s = 0{,}040\text{ m}$: $J_{b,z} = 3(4000\text{ A/m}^3)(0{,}040\text{ m}) = 480\text{ A/m}^2$ ao longo de $+\hat{\mathbf{z}}$.
2. Corrente superficial ligada em $s = R = 0{,}050\text{ m}$ com normal exterior $\hat{\mathbf{n}} = \hat{\mathbf{s}}$ ($\hat{\boldsymbol{\phi}}\times\hat{\mathbf{s}} = -\hat{\mathbf{z}}$):
$$\mathbf{K}_b = (k R^2 \hat{\boldsymbol{\phi}})\times\hat{\mathbf{s}} = -(4000)(0{,}050)^2\hat{\mathbf{z}} = -10{,}0\hat{\mathbf{z}}\text{ A/m}.$$
3. Verifique a conservação da corrente ligada total: $I_{b,\text{vol}} = \int_0^R (3ks)(2\pi s\,ds) = 2\pi k R^3$; $I_{b,\text{surf}} = K_{b,z}(2\pi R) = -2\pi k R^3$, somando zero!
Verificação de unidades: $(\text{A/m}^3)\cdot\text{m} = \text{A/m}^2$ para $J_b$ e $(\text{A/m}^3)\cdot\text{m}^2 = \text{A/m}$ para $K_b$.

## Casos limites e validade

- **Propriedade estacionária de divergente nulo:** $\nabla\cdot\mathbf{J}_b = \nabla\cdot(\nabla\times\mathbf{M}) \equiv 0$ identicamente, garantindo que as correntes ligadas sempre formem espiras fechadas com acúmulo de carga líquido nulo.
- **Limite desmagnetizante de ímã curto ($L \sim R$):** Para um ímã em barra finito, os efeitos de extremidade produzem um campo desmagnetizante que se opõe a $\mathbf{M}$ no interior, de modo que $B < \mu_0 M_0$; o limite de solenoide $B = \mu_0 M_0$ exige $L \gg R$.

### Erro comum

Inverter a ordem do produto vetorial para $\hat{\mathbf{n}}\times\mathbf{M}$ em vez de $\mathbf{M}\times\hat{\mathbf{n}}$ (o que troca o sentido de $\mathbf{K}_b$), ou supor que $\mathbf{J}_b$ é sempre nulo no interior de todo objeto magnetizado mesmo quando $\mathbf{M}$ varia com a posição.

## Conceitos relacionados

Esta aula se apoia em Momentos de dipolo magnético e campos distantes e no Rotacional de um campo plano. Ela fornece a base para o Campo magnético auxiliar H e meios lineares.
