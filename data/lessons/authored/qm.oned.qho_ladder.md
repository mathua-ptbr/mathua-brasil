# Operadores escada de criação e aniquilação

Paul Dirac descobriu uma solução algébrica para o oscilador harmônico quântico que contorna completamente as equações diferenciais. Fatorar $\hat{H} = \frac{1}{2m}(\hat{p}^2 + m^2\omega^2\hat{x}^2)$ em operadores adjuntos de abaixamento e levantamento $\hat{a}$ e $\hat{a}^\dagger$ deriva cada autovalor de energia, elemento de matriz e regra de seleção de dipolo a partir de um único comutador $[\hat{a}, \hat{a}^\dagger] = 1$. Esta álgebra de escada forma a espinha dorsal da segunda quantização para fótons, fônons e campos quânticos relativísticos.

## Definições dos operadores escada e álgebra de comutação

Defina $\hat{a} = \frac{1}{\sqrt{2}}(\hat{x}/x_0 + i\hat{p}/p_0)$ e $\hat{a}^\dagger = \frac{1}{\sqrt{2}}(\hat{x}/x_0 - i\hat{p}/p_0)$ com $x_0 = \sqrt{\hbar/(m\omega)}$ e $p_0 = \sqrt{m\hbar\omega}$. De $[\hat{x}, \hat{p}] = i\hbar$ seguem $[\hat{a}, \hat{a}^\dagger] = 1$ e $\hat{H} = \hbar\omega(\hat{N} + \frac{1}{2})$, onde $\hat{N} = \hat{a}^\dagger\hat{a}$ tem autovalores $n = 0, 1, 2, \dots$.

## Ação sobre os estados de número de Fock

Sobre estados de Fock normalizados $|n\rangle$, $\hat{a}|n\rangle = \sqrt{n}\,|n - 1\rangle$ ($\hat{a}|0\rangle = 0$) e $\hat{a}^\dagger|n\rangle = \sqrt{n + 1}\,|n + 1\rangle$. Cada autoestado excitado se constrói algebricamente a partir do vácuo como $|n\rangle = [(\hat{a}^\dagger)^n/\sqrt{n!}]|0\rangle$.

## Elementos de matriz, produtos de incerteza e regras de seleção

Invertendo, obtém-se $\hat{x} = (x_0/\sqrt{2})(\hat{a} + \hat{a}^\dagger)$ e $\hat{p} = (i p_0/\sqrt{2})(\hat{a}^\dagger - \hat{a})$. Portanto $\langle m|\hat{x}|n\rangle \neq 0$ apenas para $\Delta n = \pm 1$, enquanto $\langle n|\hat{x}^2|n\rangle = (n + \frac{1}{2})x_0^2$ e $\langle n|\hat{p}^2|n\rangle = (n + \frac{1}{2})p_0^2$ fornecem a incerteza exata $\sigma_x\sigma_p = (n + \frac{1}{2})\hbar$.

## Definição

Com $x_0 = \sqrt{\hbar/(m\omega)}$ ($\mathrm{m}$) e $p_0 = \sqrt{m\hbar\omega}$ ($\mathrm{kg\cdot m/s}$), os operadores adimensionais $\hat{a}, \hat{a}^\dagger$ obedecem $[\hat{a}, \hat{a}^\dagger] = 1$, $\hat{H} = \hbar\omega(\hat{a}^\dagger\hat{a} + \frac{1}{2})$, $\hat{a}|n\rangle = \sqrt{n}|n-1\rangle$, $\hat{a}^\dagger|n\rangle = \sqrt{n+1}|n+1\rangle$, $\hat{x} = \frac{x_0}{\sqrt{2}}(\hat{a} + \hat{a}^\dagger)$ e $\hat{p} = \frac{ip_0}{\sqrt{2}}(\hat{a}^\dagger - \hat{a})$.

## Dedução

De $[\hat{x}, \hat{p}] = i\hbar$ e $x_0 p_0 = \hbar$, a expansão direta fornece $[\hat{a}, \hat{a}^\dagger] = 1$ e $\hat{a}^\dagger\hat{a} = \hat{H}/(\hbar\omega) - \frac{1}{2}$. Como $[\hat{H}, \hat{a}^\dagger] = \hbar\omega\hat{a}^\dagger$ e $[\hat{H}, \hat{a}] = -\hbar\omega\hat{a}$, os operadores escada deslocam a energia em $\pm\hbar\omega$. A não negatividade $\|\hat{a}|\psi\rangle\|^2 = \langle\hat{N}\rangle \ge 0$ força $\hat{a}|0\rangle = 0$ em $E_0 = \frac{1}{2}\hbar\omega$, fixando $E_n = (n + \frac{1}{2})\hbar\omega$ e $\|\hat{a}|n\rangle\|^2 = n$.

## Exemplo resolvido

Para o estado de Fock $|4\rangle$, calcule $\langle 5|\hat{x}|4\rangle/x_0$, $\langle 4|\hat{x}^2|4\rangle/x_0^2$, $\sigma_x\sigma_p/\hbar$ e $\langle 6|\hat{x}^2|4\rangle/x_0^2$.

1. Dipolo: $\langle 5|\hat{a}^\dagger|4\rangle/\sqrt{2} = \sqrt{5/2} \approx 1,581$.
2. Variância: $\langle 4|\frac{1}{2}(2\hat{N} + 1)|4\rangle = 4,5$; por simetria $\langle 4|\hat{p}^2|4\rangle/p_0^2 = 4,5 \implies \sigma_x\sigma_p = 4,5\hbar$.
3. Dois passos: $\frac{1}{2}\langle 6|(\hat{a}^\dagger)^2|4\rangle = \sqrt{30}/2 \approx 2,739$.

## Casos limites e validade

Em $n = 0$, $\sigma_x\sigma_p = \frac{1}{2}\hbar$ satura a incerteza de Heisenberg. Quando $n \to \infty$, $\sqrt{n + 1} \approx \sqrt{n}$ faz $\hat{a}, \hat{a}^\dagger$ comutarem assintoticamente como amplitudes clássicas. A desacoplagem exata por escada vale apenas para hamiltonianas puramente quadráticas; termos anarmônicos $\lambda\hat{x}^4$ misturam estados por $\Delta n = \pm 2, \pm 4$.

### Erro comum

Um erro algébrico frequente é expandir $(\hat{a} + \hat{a}^\dagger)^2$ como $\hat{a}^2 + (\hat{a}^\dagger)^2 + 2\hat{a}^\dagger\hat{a}$, esquecendo que $\hat{a}\hat{a}^\dagger = \hat{a}^\dagger\hat{a} + 1$. Omitir esse $+1$ produz falsamente $\langle 0|\hat{x}^2|0\rangle = 0$.

## Conceitos relacionados

Esta aula se baseia em Autofunções analíticas do oscilador harmônico quântico. Ela leva diretamente a Estados coerentes do oscilador harmônico e Partícula carregada em um campo magnético e níveis de Landau.
