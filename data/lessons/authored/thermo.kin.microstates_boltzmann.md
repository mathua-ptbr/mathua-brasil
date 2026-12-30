# Microestados, multiplicidade e entropia de Boltzmann

Por que um sistema isolado evolui irreversivelmente em direção ao equilíbrio? Ludwig Boltzmann descobriu a resposta microscópica: o equilíbrio é simplesmente o macroestado realizado por um número esmagadoramente maior de configurações microscópicas (**microestados**) do que qualquer outro. Tomar o logaritmo da contagem de microestados $\Omega$ converte probabilidades multiplicativas na entropia termodinâmica aditiva $S = k_B \ln \Omega$, unificando a teoria das probabilidades com a segunda lei da termodinâmica.

## Multiplicidade de sistemas de dois estados e de rede

Para $N$ partículas de dois estados distinguíveis e sem interação (como dipolos de spin-$1/2$ em campo magnético nulo) com $k$ spins para cima e $N - k$ spins para baixo, a **multiplicidade** é o coeficiente binomial
$$\Omega(N, k) = \binom{N}{k} = \frac{N!}{k!(N - k)!}.$$
Para dois subsistemas independentes $A$ e $B$ em macroestados específicos, a multiplicidade combinada se multiplica: $\Omega_{AB} = \Omega_A \Omega_B$.

## Entropia de Boltzmann S = k_B ln Omega

Definindo a **entropia de Boltzmann** por
$$S = k_B \ln \Omega$$
transformamos multiplicidades multiplicativas em uma função de estado extensiva e aditiva: $S_{AB} = k_B \ln(\Omega_A \Omega_B) = S_A + S_B$. Para $n$ mols de unidades independentes, cada uma com $g$ microestados degenerados, $\Omega = g^{n N_A}$ fornece $S = n R \ln g$.

## Multiplicidade do sólido de Einstein e escala de Stirling

Em um **sólido de Einstein** de $N$ osciladores harmônicos distinguíveis compartilhando $q$ quanta de energia indistinguíveis, a combinatória de estrelas e barras fornece
$$\Omega(N, q) = \binom{q + N - 1}{q} = \frac{(q + N - 1)!}{q!(N - 1)!}.$$
Para $N \gg 1$ macroscópico, a fórmula de Stirling $\ln(N!) \approx N \ln N - N$ torna $\ln \Omega$ analítico e mostra que o pico de multiplicidade se estreita como $1/\sqrt{N}$.

## Definição

Um **microestado** especifica a configuração microscópica completa de cada partícula; um **macroestado** fixa os observáveis macroscópicos ($U, V, N$). A **multiplicidade** $\Omega \ge 1$ é a contagem adimensional de microestados compatíveis com um macroestado e a **entropia de Boltzmann** $S = k_B \ln \Omega$ tem unidade SI $\text{J/K}$ ($k_B = 1,381 \times 10^{-23}\text{ J/K}$).

## Dedução

Buscamos uma função suave $S(\Omega)$ que seja estritamente crescente e aditiva entre subsistemas independentes: $S(\Omega_1 \Omega_2) = S(\Omega_1) + S(\Omega_2)$. Derivando em relação a $\Omega_1$ obtemos $\Omega_2 S'(\Omega_1 \Omega_2) = S'(\Omega_1)$. Fazendo $\Omega_1 = 1$ resulta $\Omega_2 S'(\Omega_2) = S'(1) \equiv k$, logo $S'(\Omega) = k / \Omega$. Integrando com $S(1) = 0$ (terceira lei para um estado fundamental único) obtemos $S(\Omega) = k \ln \Omega$. Comparando a expansão livre de um gás ideal ($\Omega_2/\Omega_1 = (V_2/V_1)^N \implies \Delta S = N k \ln(V_2/V_1)$) com a entropia de Clausius $\Delta S = nR \ln(V_2/V_1)$ fixamos $k = R/N_A = k_B$.

## Exemplo resolvido

Um sólido de Einstein tem $N = 4$ osciladores compartilhando $q = 3$ quanta de energia. Encontre sua multiplicidade $\Omega(4, 3)$ e a entropia de Boltzmann $S/k_B$. Calcule também $\Omega(8, 4)$ para um paramagneto de 8 spins com 4 spins para cima.

Para o sólido de Einstein:
$$\Omega(4, 3) = \binom{3 + 4 - 1}{3} = \binom{6}{3} = \frac{6 \times 5 \times 4}{3 \times 2 \times 1} = 20, \qquad \frac{S}{k_B} = \ln 20 \approx 2,996.$$
Para o sistema de spins:
$$\Omega(8, 4) = \binom{8}{4} = \frac{8 \times 7 \times 6 \times 5}{24} = 70, \qquad \frac{S}{k_B} = \ln 70 \approx 4,248.$$
Verificação dimensional: $\Omega$ e $S/k_B$ são adimensionais; multiplicando por $k_B = 1,381 \times 10^{-23}\text{ J/K}$ obtemos $S$ em $\text{J/K}$.

## Casos limites e validade

Quando $\Omega = 1$ (um estado fundamental único em $T = 0$), $S = k_B \ln 1 = 0$, recuperando microscopicamente a terceira lei de Planck. No limite termodinâmico $N \to \infty$, o pico de equilíbrio se torna arbitrariamente estreito (largura $\sim 1/\sqrt{N}$), explicando por que flutuações macroscópicas afastando-se da entropia máxima nunca são observadas. A fórmula de Boltzmann pressupõe probabilidades a priori iguais para todos os microestados acessíveis de um sistema isolado.

### Erro comum

Calcular a multiplicidade de um sólido de Einstein como $N^q$ trata os quanta de energia como bolas rotuladas *distinguíveis*, em vez de unidades de energia indistinguíveis. Quanta idênticos obedecem a estrelas e barras $\binom{q + N - 1}{q}$, não $N^q$.

## Conceitos relacionados

Esta aula se baseia em Cálculo de entropia para gases ideais e mistura e em Combinações. Ela prepara diretamente para Conjunto microcanônico e volume do espaço de fase e Função de partição do gás ideal clássico e paradoxo de Gibbs.
