# Fluidos newtonianos e as equações de Navier-Stokes

Para um fluido newtoniano, a tensão viscosa é linearmente proporcional ao tensor taxa de deformação: $\boldsymbol{\tau} = 2\mu\mathbf{D}$ mais um termo de viscosidade volumétrica para escoamento compressível. Substituindo isso no momento de Cauchy, obtêm-se as equações de Navier-Stokes, que equilibram inércia, gradiente de pressão, difusão viscosa e força de corpo. As equações contêm dois coeficientes de transporte, a viscosidade dinâmica $\mu$ e a densidade $\rho$, cuja razão é a viscosidade cinemática $\nu$, que governa a difusão de momento. Soluções exatas e argumentos de escala baseiam-se diretamente nesse equilíbrio.

## Equação de momento para escoamento newtoniano

Para escoamento newtoniano incompressível, a equação de momento de Navier-Stokes é
$$\rho\frac{D\mathbf{u}}{Dt} = -\nabla p + \mu\nabla^2\mathbf{u} + \rho\mathbf{g}.$$
Em um escoamento de cisalhamento unidimensional, a componente x é $a_x = -(1/\rho)dp/dx + (\mu/\rho)d^2u/dy^2$. Com $\rho = 1000\text{ kg/m}^3$, $dp/dx = 1000\text{ Pa/m}$, $\mu = 1,0\text{ Pa s}$ e $d^2u/dy^2 = 2000\text{ m}^{-1}\text{s}^{-1}$, $a_x = -1,0 + 1,0(2000)/1000 = 1,0\text{ m/s}^2$. O gradiente de pressão e a difusão viscosa podem atuar no mesmo sentido ou em sentidos opostos, dependendo dos sinais; a equação diz que a aceleração é o resultado líquido ponderado pela densidade.

## Viscosidade dinâmica e cinemática

A viscosidade dinâmica $\mu$ tem unidades de Pa s, enquanto a viscosidade cinemática $\nu = \mu/\rho$ tem unidades de m²/s e mede a difusividade de momento. Um líquido com viscosidade dinâmica $5\text{ mPa s} = 5\times10^{-3}\text{ Pa s}$ e densidade $1000\text{ kg/m}^3$ tem
$$\nu = \frac{5\times10^{-3}}{1000} = 5,00\times10^{-6}\text{ m}^2/\text{s} = 5,00\text{ mm}^2/\text{s}.$$
A água próxima à temperatura ambiente tem $\nu \approx 1\text{ mm}^2/\text{s}$, o ar tem $\nu \approx 15\text{ mm}^2/\text{s}$ apesar de sua viscosidade dinâmica muito menor, porque a densidade do ar é cerca de mil vezes menor. A viscosidade cinemática aparece no número de Reynolds e na difusão de vorticidade.

## Viscosidade a partir da tensão de cisalhamento e da taxa de cisalhamento

Para cisalhamento simples newtoniano, $\tau = \mu\dot\gamma$, logo $\mu = \tau/\dot\gamma$ e $\nu = \tau/(\rho\dot\gamma)$. Se um fluido de densidade $800\text{ kg/m}^3$ suporta tensão de cisalhamento $2,0\text{ Pa}$ a uma taxa de cisalhamento $500\text{ s}^{-1}$, sua viscosidade dinâmica é $\mu = 2,0/500 = 4,00\times10^{-3}\text{ Pa s}$, e sua viscosidade cinemática é
$$\nu = \frac{4,00\times10^{-3}}{800} = 5,00\times10^{-6}\text{ m}^2/\text{s} = 5,00\text{ mm}^2/\text{s}.$$
A relação linear entre tensão e taxa de cisalhamento é a propriedade que define um fluido newtoniano; fluidos não newtonianos têm viscosidade aparente que depende da taxa de cisalhamento ou do tempo. A relação pressupõe cisalhamento laminar estacionário com temperatura mantida constante.

## Definições e equações governantes

Para um fluido newtoniano compressível, a tensão viscosa é $\tau_{ij} = \mu(\partial_i u_j + \partial_j u_i - \frac{2}{3}\delta_{ij}\partial_k u_k) + \zeta\delta_{ij}\partial_k u_k$, onde $\mu$ é a viscosidade dinâmica de cisalhamento e $\zeta$ é a viscosidade volumétrica. Para escoamento incompressível $\partial_k u_k = 0$ e a tensão se simplifica para $2\mu D_{ij}$. Substituindo no momento de Cauchy $\rho Du_i/Dt = \partial_j\sigma_{ij} + \rho b_i$ com $\sigma_{ij} = -p\delta_{ij} + \tau_{ij}$ e $\mu$ constante, obtém-se a equação de Navier-Stokes incompressível $\rho D\mathbf{u}/Dt = -\nabla p + \mu\nabla^2\mathbf{u} + \rho\mathbf{b}$. A difusividade de momento é $\nu = \mu/\rho$, então dividindo pela densidade obtém-se $D\mathbf{u}/Dt = -(1/\rho)\nabla p + \nu\nabla^2\mathbf{u} + \mathbf{b}$. A aceleração convectiva não linear torna as equações difíceis, apesar de sua estrutura de difusão parabólica simples. A existência e a suavidade de soluções gerais tridimensionais permanecem um problema matemático em aberto, mas existem soluções exatas para geometrias especiais, como escoamento de Couette plano, escoamento de Poiseuille plano, escoamento de Hagen-Poiseuille em tubo e escoamento de Stokes ao redor de uma esfera.

## Dedução

Decomponha o gradiente de velocidade em partes simétrica e antissimétrica. A tensão viscosa é simétrica $2\mu D_{ij}$; contraindo seu divergente com a equação de momento obtém-se $\partial_j(2\mu D_{ij}) = \mu(\partial_j\partial_i u_j + \partial_j\partial_j u_i)$. Para escoamento incompressível $\partial_j u_j = 0$ elimina o primeiro termo, restando $\mu\partial_j\partial_j u_i = \mu\nabla^2 u_i$. A pressão é isotrópica e contribui com $-\partial_i p$. Para escoamento de cisalhamento unidimensional com apenas $u_x(y)$, a aceleração convectiva no limite estacionário totalmente desenvolvido se anula e o equilíbrio se reduz a $\mu\,d^2u/dy^2 = dp/dx$; integrando duas vezes com condições de contorno de não deslizamento, obtêm-se perfis de Couette ou de Poiseuille, dependendo das condições de contorno. Para um fluido newtoniano em cisalhamento simples, $D_{xy} = \dot\gamma/2$, logo $\tau_{xy} = 2\mu D_{xy} = \mu\dot\gamma$. A viscosidade cinemática entra quando a equação é dividida por $\rho$; ela tem dimensões de comprimento ao quadrado por tempo porque $\nu\nabla^2\mathbf{u}$ deve ter as mesmas dimensões da aceleração.

## Exemplo resolvido

Um fluido de densidade $1000\text{ kg/m}^3$ e viscosidade $1,0\text{ Pa s}$ tem gradiente de pressão $dp/dx = 1000\text{ Pa/m}$ e curvatura de velocidade $d^2u/dy^2 = 2000\text{ m}^{-1}\text{s}^{-1}$. Determine sua aceleração. Em seguida, determine a viscosidade cinemática de um líquido com $\mu = 5\text{ mPa s}$ e $\rho = 1000\text{ kg/m}^3$, e de um fluido com $\tau = 2\text{ Pa}$, $\dot\gamma = 500\text{ s}^{-1}$ e $\rho = 800\text{ kg/m}^3$.
1. Aceleração: $a = -1000/1000 + (1,0/1000)(2000) = -1,0 + 2,0 = 1,0\text{ m/s}^2$.
2. Viscosidade cinemática do líquido: $\nu = 5\times10^{-3}/1000 = 5,00\times10^{-6}\text{ m}^2/\text{s} = 5,00\text{ mm}^2/\text{s}$.
3. Viscosidade derivada da tensão: $\mu = 2/500 = 4,00\times10^{-3}\text{ Pa s}$.
4. Viscosidade cinemática: $\nu = 4,00\times10^{-3}/800 = 5,00\times10^{-6}\text{ m}^2/\text{s} = 5,00\text{ mm}^2/\text{s}$.
O sinal do termo de pressão no Passo 1 é negativo porque a pressão diminui ao longo de x, então a força de pressão acelera em +x enquanto o gradiente de pressão é positivo.

## Contraexemplo

Um estudante trata uma solução polimérica não newtoniana com viscosidade de afinamento por cisalhamento como tendo $\mu$ constante igual ao seu valor de cisalhamento nulo e usa Navier-Stokes para prever a queda de pressão em alta taxa de cisalhamento. A queda de pressão medida é menor porque a viscosidade aparente diminui com a taxa de cisalhamento; a linearidade newtoniana entre tensão e taxa de cisalhamento falha. Outro contraexemplo é usar $\mu = 0$ na equação de Navier-Stokes e então impor uma condição de contorno de não deslizamento: o escoamento invíscido de Euler não pode satisfazer o não deslizamento, então descartar o termo viscoso remove o próprio mecanismo que impõe a aderência à parede. Viscosidade e não deslizamento formam um par acoplado na modelagem de camada limite.

## Erro comum

Descartar o fator de densidade ao converter viscosidade dinâmica em cinemática ou ao calcular a aceleração a partir de $\mu\nabla^2\mathbf{u}$ é um erro comum. No termo viscoso, usar derivadas primeiras em vez do laplaciano ou omitir o fator dois entre $2\mu D_{ij}$ e $\mu\dot\gamma$ altera a tensão pela metade ou pelo dobro. Confundir viscosidade volumétrica com viscosidade de cisalhamento em escoamento compressível trata incorretamente o termo de divergência. Por fim, ignorar a aceleração convectiva $(\mathbf{u}\cdot\nabla)\mathbf{u}$ em escoamento de alto número de Reynolds leva a conclusões de escoamento rastejante que falham gravemente.

## Conceitos relacionados

Esta aula se baseia na equação de momento de Cauchy e em Modelagem constitutiva e indiferença de referencial. Ela fornece a base para as soluções exatas de Couette e Poiseuille, transporte de vorticidade, escoamento de Stokes e teoria da camada limite.
