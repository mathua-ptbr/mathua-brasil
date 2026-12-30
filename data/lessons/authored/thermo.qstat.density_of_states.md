# Densidade de estados quântica no espaço de momentos

Substituir somas discretas sobre vetores de onda quânticos $\mathbf{k}$ por integrais suaves exige saber quantos orbitais de partícula única cabem em cada intervalo de energia $[E, E + dE]$. Essa função de ponderação — a **densidade de estados** $g(E)$ — depende puramente da dimensionalidade espacial $d$, da relação de dispersão $E(k)$ e da degenerescência de spin interna $g_s$. Ela é a espinha dorsal geométrica dos gases de Fermi, dos condensados de Bose-Einstein, da radiação de Planck e dos fônons de Debye.

## Contagem de estados k no espaço de momentos em uma caixa cúbica

Para uma partícula em uma caixa cúbica 3D de volume $V = L^3$ com condições de contorno periódicas, os vetores de onda permitidos formam uma grade $k_i = 2\pi n_i / L$ com espaçamento $2\pi/L$, de modo que cada orbital ocupa um volume no espaço $k$ de $(2\pi)^3 / V$. Incluindo a degenerescência de spin $g_s$, o número total de orbitais com $|\mathbf{k}| \le k$ é
$$N(k) = g_s \frac{\frac{4}{3}\pi k^3}{(2\pi)^3/V} = g_s \frac{V k^3}{6\pi^2}.$$

## Densidade de estados em energia g(E) em 1D, 2D e 3D

Para partículas não relativísticas com dispersão quadrática $E = \hbar^2 k^2 / (2m)$, converter $N(k)$ em $N(E)$ e derivar fornece $g(E) = dN/dE \propto E^{d/2 - 1}$:
$$g_{3\text{D}}(E) = g_s \frac{V}{4\pi^2}\left(\frac{2m}{\hbar^2}\right)^{3/2} E^{1/2}, \qquad g_{2\text{D}}(E) = g_s \frac{A m}{2\pi \hbar^2}\text{ (constante)}, \qquad g_{1\text{D}}(E) \propto E^{-1/2}.$$

## Degenerescência de spin e densidade de estados relativística com dispersão linear

Para bósons sem massa (fótons ou fônons acústicos com $E = \hbar c k$ e número de polarizações $g_s$), substituir $k = E/(\hbar c)$ em $N(k)$ em 3D fornece
$$N(E) = g_s \frac{V E^3}{6\pi^2 (\hbar c)^3} \implies g_{\text{rel}}(E) = g_s \frac{V E^2}{2\pi^2 (\hbar c)^3} \propto E^2.$$

## Definição

A **densidade de estados** $g(E) = dN/dE$ tem unidade no SI $\text{J}^{-1}$ (ou $\text{J}^{-1}\text{m}^{-3}$ por unidade de volume), de modo que $g(E)\,dE$ é o número adimensional de estados quânticos de partícula única em $[E, E + dE]$. Aqui $V$ ($\text{m}^3$), $k$ ($\text{m}^{-1}$) e $\hbar = 1,055 \times 10^{-34}\text{ J}\cdot\text{s}$.

## Dedução

Com condições de contorno de parede rígida $\psi = 0$ nas faces de um cubo de lado $L$, $k_x, k_y, k_z = \pi n_i / L$ com inteiros *positivos* $n_i \ge 1$, dando volume de célula em $k$ igual a $(\pi/L)^3$ restrito ao octante positivo ($\frac{1}{8}$ da esfera). Assim,
$$N(k) = g_s \frac{\frac{1}{8}\left(\frac{4}{3}\pi k^3\right)}{(\pi/L)^3} = g_s \frac{V k^3}{6\pi^2},$$
idêntico ao caso de condições de contorno periódicas. Substituir $k = \sqrt{2mE}/\hbar$ fornece $N(E) = g_s \frac{V}{6\pi^2}(2m/\hbar^2)^{3/2} E^{3/2}$; derivar em relação a $E$ produz $g_{3\text{D}}(E) = g_s \frac{V}{4\pi^2}(2m/\hbar^2)^{3/2} E^{1/2}$.

## Exemplo resolvido

Um gás não relativístico 3D ($g(E) = C V E^{1/2}$) tem $g(E_0) = 1,20 \times 10^{22}\text{ J}^{-1}$ em $E_0 = 4,0\text{ eV}$ no volume $V_0$. Encontre $g(E)$ quando a energia sobe para $E_1 = 9,0\text{ eV}$ e o volume dobra para $V_1 = 2 V_0$. Encontre também a razão $N_{\text{rel}}(2E)/N_{\text{rel}}(E)$ para fótons em 3D.

Como $g_{3\text{D}}(E) \propto V E^{1/2}$:
$$g(E_1, V_1) = g(E_0, V_0)\left(\frac{V_1}{V_0}\right)\left(\frac{E_1}{E_0}\right)^{1/2} = (1,20 \times 10^{22})(2)\sqrt{\frac{9,0}{4,0}} = (2,40 \times 10^{22})(1,5) = 3,60 \times 10^{22}\text{ J}^{-1}.$$
Para fótons em 3D, $N(E) \propto E^3$, de modo que dobrar a energia de corte multiplica a contagem de estados por $2^3 = 8$. Verificação dimensional: todas as razões são adimensionais, preservando $\text{J}^{-1}$.

## Casos limites e validade

No limite macroscópico $L \to \infty$, o espaçamento entre níveis $\Delta E \propto L^{-2} \to 0$ torna-se muito menor que $k_B T$, justificando a integral no contínuo $\sum_k \to \int g(E)\,dE$. Em pontos quânticos ou nanofios mesoscópicos, onde $\Delta E \gtrsim k_B T$, a densidade de estados no contínuo falha e os níveis discretos de energia devem ser somados diretamente. Observe também que $g_{3\text{D}}(0) = 0$, o que suprime estados de baixa energia a menos que um condensado macroscópico de estado fundamental se forme separadamente (como no CBE).

### Erro comum

Esquecer de dividir por 8 ao usar $k_i = \pi n_i / L$ com parede rígida (contando todos os oito octantes em vez de apenas $n_i > 0$) superestima $N(k)$ e $g(E)$ por um fator de 8. As condições de contorno periódicas evitam automaticamente essa armadilha de sinal.

## Conceitos relacionados

Esta aula se apoia em Conjunto microcanônico e volume do espaço de fases e Integrais triplas sobre uma caixa. Ela dá suporte direto a Bósons e férmions indistinguíveis em conjuntos grande canônicos e Perturbações dependentes do tempo e regra de ouro de Fermi.
