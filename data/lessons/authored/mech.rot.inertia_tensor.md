# Tensor de inércia e eixos principais

Quando um corpo rígido gira em torno de um eixo arbitrário em três dimensões, seu vetor momento angular $\mathbf{L}$ geralmente não aponta ao longo de seu vetor velocidade angular $\boldsymbol{\omega}$ — um pneu de carro desbalanceado oscila violentamente em seu eixo exatamente por esse motivo! Substituir o momento de inércia escalar $I$ pelo tensor de inércia simétrico $3 \times 3$ $\mathbf{I}$ mapeia qualquer $\boldsymbol{\omega}$ de forma limpa para $\mathbf{L} = \mathbf{I}\boldsymbol{\omega}$. Diagonalizar $\mathbf{I}$ revela três eixos principais ortogonais ao longo dos quais $\mathbf{L}$ e $\boldsymbol{\omega}$ se alinham sem oscilação no mancal.

## Definição

Para $N$ massas pontuais $m_\alpha > 0$ ($\text{kg}$) em posições no referencial do corpo $\mathbf{r}_\alpha = (x_\alpha, y_\alpha, z_\alpha)$ ($\text{m}$), o tensor de inércia $\mathbf{I}$ ($\text{kg}\cdot\text{m}^2$, dimensão $[M][L]^2$) é a matriz real simétrica $3 \times 3$ com entradas
$$I_{ij} = \sum_{\alpha=1}^{N} m_\alpha\left(r_\alpha^2\delta_{ij} - r_{\alpha,i} r_{\alpha,j}\right).$$
Explicitamente, os momentos diagonais são $I_{xx} = \sum m_\alpha(y_\alpha^2 + z_\alpha^2)$ (e permutações cíclicas) e os produtos de inércia fora da diagonal são $I_{xy} = I_{yx} = -\sum m_\alpha x_\alpha y_\alpha$ (e permutações cíclicas). O momento angular é $\mathbf{L} = \mathbf{I}\boldsymbol{\omega}$ e a energia cinética de rotação é $K_{\text{rot}} = \frac{1}{2}\boldsymbol{\omega}^T \mathbf{I}\boldsymbol{\omega}$.

## Cálculo das componentes do tensor de inércia e dos produtos de inércia

As entradas diagonais $I_{xx}, I_{yy}, I_{zz} \ge 0$ obedecem à desigualdade triangular $I_{xx} + I_{yy} \ge I_{zz}$ (a igualdade vale apenas para uma lâmina plana no plano $xy$). Os produtos de inércia fora da diagonal ($I_{xy}, I_{xz}, I_{yz}$) podem ser positivos, negativos ou nulos; eles medem a assimetria de massa em relação aos planos coordenados e se anulam sempre que um plano coordenado é um plano de simetria especular.

## Eixos principais e autovalores do tensor de inércia

Como $\mathbf{I}$ é real e simétrica, o teorema espectral garante três momentos principais reais não negativos $(I_1, I_2, I_3)$ e três autovetores unitários mutuamente ortogonais $(\hat{\mathbf{e}}_1, \hat{\mathbf{e}}_2, \hat{\mathbf{e}}_3)$ satisfazendo $\mathbf{I}\hat{\mathbf{e}}_k = I_k\hat{\mathbf{e}}_k$. Girar em torno de qualquer eixo principal dá $\mathbf{L} = I_k\boldsymbol{\omega}$ paralelo a $\boldsymbol{\omega}$.

## Inércia direcional e energia cinética em coordenadas principais

Para rotação com $\boldsymbol{\omega} = \omega\hat{\mathbf{n}}$ ao longo de qualquer direção unitária $\hat{\mathbf{n}}$, o momento de inércia escalar em relação a $\hat{\mathbf{n}}$ é $I_{\hat{\mathbf{n}}} = \hat{\mathbf{n}}^T \mathbf{I}\hat{\mathbf{n}}$. Na base dos eixos principais, $\boldsymbol{\omega} = (\omega_1, \omega_2, \omega_3)$ fornece
$$\mathbf{L} = (I_1\omega_1, I_2\omega_2, I_3\omega_3), \qquad K_{\text{rot}} = \frac{1}{2}\left(I_1\omega_1^2 + I_2\omega_2^2 + I_3\omega_3^2\right).$$

## Dedução

Para um corpo rígido girando em torno de um ponto fixo $O$ com $\mathbf{v}_\alpha = \boldsymbol{\omega} \times \mathbf{r}_\alpha$, calcule o momento angular total usando a identidade BAC-CAB $\mathbf{A}\times(\mathbf{B}\times\mathbf{C}) = (\mathbf{A}\cdot\mathbf{C})\mathbf{B} - (\mathbf{A}\cdot\mathbf{B})\mathbf{C}$:
$$\mathbf{L} = \sum_\alpha m_\alpha \mathbf{r}_\alpha \times (\boldsymbol{\omega} \times \mathbf{r}_\alpha) = \sum_\alpha m_\alpha\left[r_\alpha^2\boldsymbol{\omega} - (\mathbf{r}_\alpha\cdot\boldsymbol{\omega})\mathbf{r}_\alpha\right].$$
Escrevendo a $i$-ésima componente, obtém-se $L_i = \sum_j \left[\sum_\alpha m_\alpha(r_\alpha^2\delta_{ij} - r_{\alpha,i}r_{\alpha,j})\right]\omega_j = \sum_j I_{ij}\omega_j$. A energia cinética segue de forma idêntica: $K_{\text{rot}} = \frac{1}{2}\sum_\alpha m_\alpha (\boldsymbol{\omega}\times\mathbf{r}_\alpha)\cdot\mathbf{v}_\alpha = \frac{1}{2}\boldsymbol{\omega}\cdot\mathbf{L} = \frac{1}{2}\boldsymbol{\omega}^T\mathbf{I}\boldsymbol{\omega}$.

## Exemplo resolvido

Duas massas pontuais idênticas $m = 2\text{ kg}$ estão rigidamente fixadas em $(1, 1, 0)\text{ m}$ e $(-1, -1, 0)\text{ m}$ no plano $xy$. Calcule $I_{xx}$, $I_{yy}$, $I_{xy}$ e os momentos principais $(I_1, I_2, I_3)$.

Calcule as entradas: $I_{xx} = 2(1^2 + 0) + 2((-1)^2 + 0) = 4\text{ kg}\cdot\text{m}^2$, $I_{yy} = 2(1^2 + 0) + 2((-1)^2 + 0) = 4\text{ kg}\cdot\text{m}^2$, $I_{zz} = 2(2) + 2(2) = 8\text{ kg}\cdot\text{m}^2$ e $I_{xy} = -[2(1)(1) + 2(-1)(-1)] = -4\text{ kg}\cdot\text{m}^2$ (com $I_{xz} = I_{yz} = 0$). O bloco $2\times 2$ superior esquerdo é $\begin{pmatrix} 4 & -4 \\ -4 & 4 \end{pmatrix}$, cujos autovalores satisfazem $(4 - \lambda)^2 - 16 = 0 \implies \lambda = 0$ e $\lambda = 8$. Assim, $(I_1, I_2, I_3) = (0, 8, 8)\text{ kg}\cdot\text{m}^2$ — confirmando que o eixo da haste ao longo de $(1, 1, 0)$ tem inércia nula, enquanto ambos os eixos perpendiculares têm $2(2)(\sqrt{2})^2 = 8\text{ kg}\cdot\text{m}^2$.

## Casos limites e validade

Um pião esférico ($I_1 = I_2 = I_3$, como um cubo ou uma esfera uniforme) tem $\mathbf{I} = I_0\mathbf{1}$, de modo que todo eixo que passa por seu centro é um eixo principal e $\mathbf{L} \parallel \boldsymbol{\omega}$ sempre. Um pião simétrico tem dois momentos principais iguais ($I_1 = I_2 \neq I_3$). Observe que $\mathbf{I}$ é constante no referencial fixo ao corpo; no referencial fixo ao laboratório, $\mathbf{I}(t) = R(t)\mathbf{I}_{\text{body}}R(t)^T$ gira continuamente com o tempo.

### Erro comum

Os estudantes rotineiramente omitem o sinal de menos no produto de inércia fora da diagonal $I_{xy} = -\sum m_\alpha x_\alpha y_\alpha$, o que gira os eixos principais calculados em $90^\circ$ ou inverte o sinal dos torques de mancal fora do eixo. Sempre mantenha o sinal de menos proveniente de $r^2\delta_{ij} - r_i r_j$.

## Conceitos relacionados

Esta aula se baseia em Momento de inércia e teorema dos eixos paralelos e em Diagonalização de matrizes. Ela leva diretamente às equações de Euler para a dinâmica de corpos rígidos.
