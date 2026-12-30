# Polarização dielétrica e cargas ligadas

Os isolantes não possuem elétrons de condução livres, mas suas moléculas ainda respondem a campos elétricos: as nuvens eletrônicas se deslocam em relação aos núcleos (polarização eletrônica) e os dipolos moleculares permanentes giram em direção ao campo (polarização orientacional). Macroscopicamente, essa resposta coletiva é descrita pelo vetor polarização $\mathbf{P}(\mathbf{r})$, o momento de dipolo elétrico por unidade de volume. Notavelmente, o campo elétrico macroscópico criado por um dielétrico polarizado é matematicamente idêntico ao campo no vácuo de duas distribuições efetivas de carga: uma densidade de carga ligada superficial $\sigma_b$, onde as cadeias de dipolos terminam nas fronteiras, e uma densidade de carga ligada volumétrica $\rho_b$, onde a polarização varia espacialmente no interior do material.

## Densidade de carga ligada superficial a partir da polarização

Na fronteira de um dielétrico polarizado com versor normal externo $\hat{\mathbf{n}}$, as extremidades não compensadas dos dipolos microscópicos criam uma densidade de carga ligada superficial
$$\sigma_b = \mathbf{P} \cdot \hat{\mathbf{n}}.$$
Onde $\mathbf{P}$ aponta para fora do dielétrico, acumulam-se extremidades positivas dos dipolos ($\sigma_b > 0$); onde $\mathbf{P}$ entra no dielétrico, aparecem extremidades negativas ($\sigma_b < 0$).

## Densidade de carga ligada volumétrica a partir do divergente da polarização

Sempre que o vetor polarização $\mathbf{P}(\mathbf{r})$ não for espacialmente uniforme, dipolos moleculares adjacentes deixam de se cancelar no interior do volume, deixando uma densidade de carga ligada volumétrica resultante
$$\rho_b = -\nabla \cdot \mathbf{P}.$$
Em coordenadas cartesianas, $\rho_b = -(\partial P_x/\partial x + \partial P_y/\partial y + \partial P_z/\partial z)$. No interior de uma placa uniformemente polarizada ($\mathbf{P} = \text{const}$), $\rho_b = 0$ identicamente e toda a carga ligada reside nas faces externas.

## Momento de dipolo total e neutralidade das cargas ligadas

Para um dielétrico eletricamente neutro de volume $\mathcal{V}$, a polarização apenas desloca cargas ligadas por distâncias atômicas, sem criar ou destruir carga líquida. Consequentemente, a carga ligada total sempre soma zero:
$$Q_{b,\text{tot}} = \oint_{\partial\mathcal{V}} \sigma_b\,dA + \int_{\mathcal{V}} \rho_b\,d\tau = \oint_{\partial\mathcal{V}} \mathbf{P}\cdot d\mathbf{A} - \int_{\mathcal{V}} (\nabla\cdot\mathbf{P})\,d\tau = 0.$$
Enquanto isso, o momento de dipolo total do corpo é $\mathbf{p}_{\text{tot}} = \int_{\mathcal{V}} \mathbf{P}\,d\tau$, que se reduz a $p_{\text{tot}} = P\mathcal{V}$ para polarização uniforme.

## Definição

A polarização $\mathbf{P}(\mathbf{r}) = d\mathbf{p}/d\tau$ é o momento de dipolo elétrico por unidade de volume, com unidade SI coulomb por metro quadrado ($\text{C/m}^2$, dimensão $\text{I}\cdot\text{T}\cdot\text{L}^{-2}$). Observe que $\mathbf{P}$ tem exatamente as mesmas unidades que a densidade de carga superficial $\sigma_b$. A densidade de carga ligada volumétrica $\rho_b$ tem unidade SI $\text{C/m}^3$. O versor normal externo $\hat{\mathbf{n}}$ sempre aponta do interior do dielétrico para a região exterior, fixando os sinais de $\sigma_b = \mathbf{P}\cdot\hat{\mathbf{n}}$ e $\rho_b = -\nabla\cdot\mathbf{P}$.

## Dedução

Cada elemento de volume $d\tau'$ no interior de um corpo polarizado $\mathcal{V}$ atua como um dipolo $d\mathbf{p} = \mathbf{P}(\mathbf{r}')\,d\tau'$ produzindo potencial eletrostático no ponto de campo $\mathbf{r}$:
$$V(\mathbf{r}) = \frac{1}{4\pi\varepsilon_0}\int_{\mathcal{V}} \frac{\mathbf{P}(\mathbf{r}')\cdot\hat{\boldsymbol{\mathcal{R}}}}{\mathcal{R}^2}\,d\tau' = \frac{1}{4\pi\varepsilon_0}\int_{\mathcal{V}} \mathbf{P}(\mathbf{r}')\cdot \nabla'\left(\frac{1}{\mathcal{R}}\right)d\tau',$$
onde $\boldsymbol{\mathcal{R}} = \mathbf{r} - \mathbf{r}'$. Integrando por partes com a identidade vetorial $\nabla'\cdot(\mathbf{P}/\mathcal{R}) = (\nabla'\cdot\mathbf{P})/\mathcal{R} + \mathbf{P}\cdot\nabla'(1/\mathcal{R})$ e aplicando o teorema da divergência, obtém-se
$$V(\mathbf{r}) = \frac{1}{4\pi\varepsilon_0}\oint_{\partial\mathcal{V}} \frac{\mathbf{P}(\mathbf{r}')\cdot\hat{\mathbf{n}}'}{\mathcal{R}}\,dA' + \frac{1}{4\pi\varepsilon_0}\int_{\mathcal{V}} \frac{-\nabla'\cdot\mathbf{P}(\mathbf{r}')}{\mathcal{R}}\,d\tau'.$$
Comparando com o potencial no vácuo de densidades de carga superficial e volumétrica, identificam-se diretamente $\sigma_b = \mathbf{P}\cdot\hat{\mathbf{n}}$ e $\rho_b = -\nabla\cdot\mathbf{P}$.

## Exemplo resolvido

Uma esfera dielétrica de raio $R = 0,20\text{ m}$ possui polarização radialmente dirigida $\mathbf{P}(\mathbf{r}) = k\mathbf{r}$ com $k = 5,0\text{ mC/m}^3 = 5,0 \times 10^{-3}\text{ C/m}^3$. Calcule $\rho_b$, $\sigma_b$ em $r = R$ e verifique que a carga ligada total se anula.

1. Calcule o divergente em coordenadas cartesianas ($\mathbf{r} = x\hat{\mathbf{x}} + y\hat{\mathbf{y}} + z\hat{\mathbf{z}}$ fornece $\nabla\cdot\mathbf{r} = 3$):
$$\rho_b = -\nabla\cdot(k\mathbf{r}) = -3k = -15,0\text{ mC/m}^3.$$
2. Calcule a densidade de carga ligada superficial em $r = R$ com normal externa $\hat{\mathbf{n}} = \hat{\mathbf{r}}$:
$$\sigma_b = \mathbf{P}(R)\cdot\hat{\mathbf{r}} = k R = (5,0\text{ mC/m}^3)(0,20\text{ m}) = +1,00\text{ mC/m}^2.$$
3. Verifique a neutralidade: $Q_{b,\text{vol}} = \rho_b(\frac{4}{3}\pi R^3) = -4\pi k R^3$; $Q_{b,\text{surf}} = \sigma_b(4\pi R^2) = +4\pi k R^3$, logo $Q_{b,\text{vol}} + Q_{b,\text{surf}} = 0$.
Verificação de unidades: $(\text{C/m}^3)\cdot\text{m} = \text{C/m}^2$.

## Casos limites e validade

- **Limite de polarização uniforme ($\mathbf{P} = P_0\hat{\mathbf{z}}$):** $\nabla\cdot\mathbf{P} = 0$, então $\rho_b = 0$ em todo o interior; apenas $\sigma_b = P_0\cos\theta$ aparece na superfície (produzindo um campo de despolarização uniforme $-P_0/(3\varepsilon_0)\hat{\mathbf{z}}$ no interior de uma esfera uniformemente polarizada).
- **Escala de média do contínuo:** Tratar $\mathbf{P}$ como um campo vetorial suave é válido apenas em volumes macroscópicos contendo muitas moléculas (escalas de comprimento $\gg 10^{-9}\text{ m}$); em distâncias atômicas, os campos moleculares discretos predominam.

### Erro comum

Omitir o sinal de menos em $\rho_b = -\nabla\cdot\mathbf{P}$ ou esquecer que $\nabla\cdot(r\hat{\mathbf{r}}) = 3$ em três dimensões (e não 1), o que quebra o cancelamento exato entre as cargas ligadas volumétricas e superficiais.

## Conceitos relacionados

Esta aula se apoia em Expansão multipolar e dipolos elétricos e Divergente. Ela fornece a base para Deslocamento elétrico D e dielétricos lineares.
