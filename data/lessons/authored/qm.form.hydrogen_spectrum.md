# Espectro de energia e degenerescência do átomo de hidrogênio

As linhas de emissão óptica nítidas do hidrogênio atômico — as séries de Lyman, Balmer e Paschen — forneceram o teste decisivo da mecânica quântica inicial. Resolver a equação de Schrödinger radial para o potencial coulombiano atrativo $V(r) = -Z e^2/(4\pi\epsilon_0 r)$ prevê exatamente a escada de Rydberg $E_n = -13.6\,\mathrm{eV}\,Z^2/n^2$ ($n = 1, 2, 3, \dots$) sem nenhum parâmetro livre. Notavelmente, as energias coulombianas não relativísticas dependem APENAS de $n$, produzindo uma degenerescência acidental em $\ell$ de $n^2$ estados espaciais ($2n^2$ com spin) enraizada na simetria oculta $SO(4)$ de Laplace-Runge-Lenz.

## Raio de Bohr e autovalores de energia coulombiana

O raio de Bohr é $a_0 = 4\pi\epsilon_0\hbar^2/(m_e e^2) \approx 0.0529\,\mathrm{nm}$ e a energia de Rydberg é $E_R = 13.606\,\mathrm{eV}$. Para qualquer íon hidrogenoide de carga nuclear $Ze$ ($\mathrm{H}, \mathrm{He}^+, \mathrm{Li}^{2+}$), as energias ligadas obedecem $E_n = -13.6\,\mathrm{eV}\,Z^2/n^2$ em relação à ionização ($E = 0$).

## Transições de Rydberg e séries espectrais

Cair de $n_i$ para $n_f < n_i$ emite um fóton de energia $\Delta E = E_R Z^2(1/n_f^2 - 1/n_i^2)$ e comprimento de onda $\lambda = hc/\Delta E$. Transições terminando em $n_f = 1, 2, 3$ formam as séries de Lyman (UV), Balmer (visível) e Paschen (IV).

## Números quânticos e degenerescência acidental $n^2$

Para o número quântico principal $n \ge 1$, as subcamadas permitidas vão de $\ell = 0, \dots, n - 1$ com $2\ell + 1$ estados cada. Somando $\sum_{\ell=0}^{n-1}(2\ell + 1) = n^2$ obtém-se a degenerescência espacial; multiplicando por 2 spins do elétron produzem-se as capacidades periódicas das camadas $2n^2 = 2, 8, 18, 32, \dots$.

## Definição

Para massa reduzida $\mu = m_e M/(m_e + M) \approx m_e$, carga nuclear $Z \in \mathbb{Z}^+$, $a_0 = 0.05292\,\mathrm{nm}$ e $E_R = 13.6\,\mathrm{eV}$:
$$E_n = -\frac{E_R Z^2}{n^2}, \qquad \Delta E_{n_i \to n_f} = E_R Z^2\left(\frac{1}{n_f^2} - \frac{1}{n_i^2}\right), \qquad g_{\text{orb}}(n) = n^2, \qquad g_{\text{tot}}(n) = 2n^2,$$
com valores coulombianos do virial $\langle T\rangle_n = -E_n$ e $\langle V\rangle_n = 2 E_n$.

## Dedução

Defina $\kappa = \sqrt{-2\mu E}/\hbar$ e $\rho = \kappa r$ na TISE radial coulombiana: $u'' = [1 - \rho_0/\rho + \ell(\ell + 1)/\rho^2]u$ com $\rho_0 = 2Z/(a_0\kappa)$. Substituindo $u(\rho) = \rho^{\ell+1}e^{-\rho}\sum_{j=0}^\infty c_j\rho^j$ obtém-se a recursão
$$c_{j+1} = \frac{2(j + \ell + 1) - \rho_0}{(j + 1)(j + 2\ell + 2)}\,c_j.$$
Impedir a divergência exponencial $e^{+\rho}$ força o término em $j_{\max} = n_r \ge 0$, fixando $\rho_0 = 2(n_r + \ell + 1) = 2n$ ($n \ge \ell + 1$). Assim, $\kappa = Z/(n a_0)$ e $E_n = -\hbar^2\kappa^2/(2\mu) = -E_R Z^2/n^2$.

## Exemplo resolvido

Um íon $\mathrm{Li}^{2+}$ ($Z = 3$) transita de $n_i = 3$ para $n_f = 2$. Usando $E_R = 13.6\,\mathrm{eV}$ e $hc = 1240\,\mathrm{eV\cdot nm}$, encontre $E_3$, $E_2$, $\Delta E$, $\lambda$ e $g_{\text{tot}}(3)$.

1. Energias ($Z^2 = 9$): $E_3 = -13.6(9)/9 = -13.6\,\mathrm{eV}$ e $E_2 = -13.6(9)/4 = -30.6\,\mathrm{eV}$. Verificação de unidade: $\mathrm{eV}$.
2. Fóton: $\Delta E = -13.6 - (-30.6) = 17.0\,\mathrm{eV}$ e $\lambda = 1240/17.0 \approx 72.94\,\mathrm{nm}$.
3. Degenerescência total ($n = 3$): $g_{\text{tot}}(3) = 2(3^2) = 18$ estados.

## Casos limites e validade

Quando $n \to \infty$, $E_n \to 0^-$ aproxima-se da ionização, enquanto o espaçamento adjacente $\Delta E \approx 2 E_R Z^2/n^3$ coincide com a frequência orbital clássica de Kepler. A massa reduzida $\mu$ reduz pela metade as energias do positrônio ($\mu = m_e/2 \implies E_1 = -6.8\,\mathrm{eV}$). A cinemática relativística, o acoplamento spin-órbita e o deslocamento de Lamb da QED removem a degenerescência em $\ell$ na ordem $\alpha^2 \sim 10^{-4}$.

### Erro comum

Os estudantes frequentemente esquecem o sinal negativo nas energias ligadas $E_n = -13.6 Z^2/n^2\,\mathrm{eV}$ ou escalam íons hidrogenoides linearmente com $Z$ em vez de $Z^2$. Lembre-se também de que $\ell$ atinge no máximo $n - 1$.

## Conceitos relacionados

Esta aula baseia-se em Equação de Schrödinger radial em potenciais centrais e Potencial elétrico e campos eletrostáticos conservativos. Ela leva diretamente a Funções de onda radiais do hidrogênio e nós orbitais e Teoria de perturbação degenerada e estrutura fina.
