# Vetor de tração e tensor de tensões de Cauchy

As forças internas em um meio contínuo atuam tanto através de superfícies quanto através de volumes. Em um ponto, a força por unidade de área através de um plano com vetor normal unitário $\mathbf{n}$ é o vetor de tração $\mathbf{t}(\mathbf{n})$. O teorema de Cauchy afirma que $\mathbf{t} = \boldsymbol{\sigma}\mathbf{n}$ para um tensor de tensões simétrico $\boldsymbol{\sigma}$, de modo que nove componentes de tensão codificam as forças de contato em todas as direções possíveis através de um ponto. A pressão é a parte isotrópica compressiva da tensão.

## Vetor de tração a partir do tensor de tensões de Cauchy

Para um tensor de tensões $\boldsymbol{\sigma}$ e vetor normal unitário $\mathbf{n}$, a tração é $\mathbf{t} = \boldsymbol{\sigma}\mathbf{n}$. No estado plano de tensões com $\sigma_{xx} = 60\text{ MPa}$, $\sigma_{yy} = 40\text{ MPa}$ e $\sigma_{xy} = 20\text{ MPa}$, e um plano cuja normal faz $30^\circ$ com o eixo x, $\mathbf{n} = (\cos 30^\circ, \sin 30^\circ)$. Então $t_x = 60(0{,}866) + 20(0{,}5) = 61{,}96\text{ MPa}$ e $t_y = 20(0{,}866) + 40(0{,}5) = 37{,}32\text{ MPa}$. O módulo da tração é
$$|\mathbf{t}| = \sqrt{t_x^2 + t_y^2} = 72{,}33\text{ MPa}.$$
As unidades são consistentes porque cada componente de tensão tem unidades de força por área.

## Componentes normal e cisalhante da tração

A tração em um plano se decompõe em uma tensão normal $\sigma_n = \mathbf{t}\cdot\mathbf{n} = \mathbf{n}\cdot\boldsymbol{\sigma}\mathbf{n}$ e uma tração cisalhante perpendicular a $\mathbf{n}$. Com $\sigma_{xx} = 60\text{ MPa}$, $\sigma_{yy} = 40\text{ MPa}$, $\sigma_{xy} = 20\text{ MPa}$ e $\theta = 30^\circ$,
$$\sigma_n = \sigma_{xx}\cos^2\theta + 2\sigma_{xy}\sin\theta\cos\theta + \sigma_{yy}\sin^2\theta = 45 + 17{,}32 + 10 = 72{,}32\text{ MPa}.$$
O módulo da tensão cisalhante restante é $\sqrt{|\mathbf{t}|^2 - \sigma_n^2} = 7{,}42\text{ MPa}$. A fórmula da tensão normal é a transformação de tensões no estado plano usada no círculo de Mohr.

## Pressão hidrostática e tensão média

Para um estado de tensões com componentes normais $\sigma_{xx}$, $\sigma_{yy}$ e $\sigma_{zz}$ e cisalhamento nulo, a pressão mecânica é o negativo da tensão normal média:
$$p = -\frac{1}{3}(\sigma_{xx} + \sigma_{yy} + \sigma_{zz}).$$
Com tensões principais $-80\text{ kPa}$, $-50\text{ kPa}$ e $-30\text{ kPa}$, todas compressivas, $p = -(-160)/3 = 53{,}33\text{ kPa}$. Se a tensão é puramente isotrópica, $\boldsymbol{\sigma} = -p\mathbf{I}$, todo plano suporta a mesma tração normal $-p$ e nenhuma tração cisalhante. A convenção de sinais aqui é tração positiva, de modo que a pressão compressiva carrega um sinal de menos.

## Definições e equações governantes

O vetor de tração $\mathbf{t}^{(\mathbf{n})}$ em um plano com vetor normal unitário $\mathbf{n}$ é a força por unidade de área exercida pelo material no lado positivo do plano sobre o lado negativo. O teorema das tensões de Cauchy afirma a existência de um tensor de segunda ordem $\sigma_{ij}$ tal que $t_i = \sigma_{ij}n_j$, com $\sigma_{ij}$ a componente de tração na direção $i$ em um plano com normal $j$. O equilíbrio do momento angular faz $\sigma_{ij} = \sigma_{ji}$ na ausência de binários de corpo ou tensões de binário. Em um plano com normal $\mathbf{n}$, a tensão normal é $\sigma_n = t_i n_i = \sigma_{ij}n_i n_j$ e a tração cisalhante é $\mathbf{t} - \sigma_n\mathbf{n}$ com módulo $\sqrt{|\mathbf{t}|^2 - \sigma_n^2}$. A pressão mecânica é $p = -\frac{1}{3}\sigma_{kk}$, definida de modo que a compressão ordinária forneça $p$ positivo.

## Dedução

Considere um pequeno elemento triangular de material com faces normais a $x$, normais a $y$ e uma face inclinada com vetor normal unitário $\mathbf{n} = (n_x,n_y)$. O equilíbrio de forças no elemento que encolhe mostra que a área da face inclinada multiplicada por sua tração é igual à soma das trações nas faces coordenadas multiplicadas por suas áreas projetadas. Dividindo pela área inclinada obtém-se $\mathbf{t} = \sigma_{xx}n_x\mathbf{e}_x + \sigma_{xy}n_x\mathbf{e}_y + \sigma_{yx}n_y\mathbf{e}_x + \sigma_{yy}n_y\mathbf{e}_y$, que é $\boldsymbol{\sigma}\mathbf{n}$. Inverter $\mathbf{n}$ inverte o sinal da tração, consistente com ação e reação. Na forma matricial $\mathbf{t} = [[\sigma_{xx},\sigma_{xy}],[\sigma_{xy},\sigma_{yy}]]\mathbf{n}$; projetar sobre $\mathbf{n}$ fornece a forma quadrática $\sigma_{xx}n_x^2 + 2\sigma_{xy}n_xn_y + \sigma_{yy}n_y^2$. Tomar o traço com um sinal de menos fornece a pressão, e a tensão isotrópica $\sigma_{ij} = -p\delta_{ij}$ satisfaz $\sigma_n = -p$ para todo $\mathbf{n}$.

## Exemplo resolvido

Um estado plano de tensões tem $\sigma_{xx} = 60\text{ MPa}$, $\sigma_{yy} = 40\text{ MPa}$ e $\sigma_{xy} = 20\text{ MPa}$. Encontre o módulo da tração e a tensão normal em um plano com normal a $30^\circ$ do eixo x, e a pressão para as tensões principais $(-80, -50, -30)\text{ kPa}$.
1. Vetor normal unitário: $(\cos 30^\circ, \sin 30^\circ) = (0{,}866, 0{,}500)$.
2. Componentes da tração: $t_x = 60(0{,}866) + 20(0{,}5) = 61{,}96\text{ MPa}$, $t_y = 20(0{,}866) + 40(0{,}5) = 37{,}32\text{ MPa}$.
3. Módulo da tração: $\sqrt{61{,}96^2 + 37{,}32^2} = 72{,}33\text{ MPa}$.
4. Tensão normal: $\sigma_n = t_x(0{,}866) + t_y(0{,}5) = 53{,}66 + 18{,}66 = 72{,}32\text{ MPa}$.
5. Pressão: $p = -(-80 - 50 - 30)/3 = 53{,}33\text{ kPa}$.

## Contraexemplo

Para um estado de tensões isotrópico $\boldsymbol{\sigma} = -p\mathbf{I}$, a tração em todo plano é $-p\mathbf{n}$, puramente normal e de mesmo módulo. Um estudante que pensa que todo campo de tensões produz cisalhamento porque tem uma representação matricial é refutado por esse estado; as entradas fora da diagonal são nulas e toda representação rotacionada permanece diagonal. Da mesma forma, em um plano cuja normal é uma direção principal, a tração cisalhante se anula mesmo quando as outras tensões normais diferem.

## Erro comum

Dois erros de sinal e convenção dominam. Tratar a pressão compressiva p como positiva no tensor de tensões e depois calcular p = -tr(sigma)/3 fornece uma pressão negativa; mantenha tração positiva e pressão positiva com o sinal de menos. Outro erro é projetar a tração com o vetor tangente em vez do normal quando se pede a tensão normal, ou esquecer que o módulo da tração inclui tanto a parte normal quanto a cisalhante.

## Conceitos relacionados

Esta aula se baseia no teorema de transporte de Reynolds e em Diagramas de corpo livre e segunda lei de Newton. Ela fornece a base para a equação do movimento de Cauchy, as tensões principais e as leis constitutivas de fluidos e sólidos.
