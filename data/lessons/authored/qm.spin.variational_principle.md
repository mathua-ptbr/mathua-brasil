# Princípio variacional de Rayleigh-Ritz

A teoria de perturbação exige uma referência solúvel próxima $\hat{H}_0$ e um pequeno parâmetro de acoplamento. Quando não existe um parâmetro pequeno — como no átomo de hélio com dois elétrons ou em moléculas poliatômicas — o princípio variacional de Rayleigh-Ritz fornece um limite superior rigoroso: para QUALQUER estado de teste normalizável $|\psi\rangle$, o quociente de Rayleigh $\langle\psi|\hat{H}|\psi\rangle/\langle\psi|\psi\rangle$ é sempre maior ou igual à energia exata do estado fundamental $E_0$. A minimização sobre os parâmetros de teste fornece energias notavelmente precisas e sustenta a teoria de Hartree-Fock, a teoria do funcional da densidade e os solucionadores quânticos variacionais de autovalores.

## Limite superior variacional para a energia do estado fundamental

Expandindo o estado normalizado $|\psi\rangle = \sum_n c_n|E_n\rangle$ ($E_0 \le E_1 \le \dots$), obtém-se $\langle\hat{H}\rangle = \sum_n |c_n|^2 E_n \ge E_0$, com igualdade se e somente se $|\psi\rangle$ for um estado fundamental exato. Como $E[\psi]$ é estacionário em $|E_0\rangle$, um erro de $\mathcal{O}(\epsilon)$ no estado causa apenas uma superestimativa de $\mathcal{O}(\epsilon^2)$ na energia.

## Otimização paramétrica de funções de onda de teste

Escolhendo uma família de teste suave $\psi(x; \alpha)$ que satisfaça as condições de contorno, calcula-se $E(\alpha) = \langle T\rangle(\alpha) + \langle V\rangle(\alpha)$ e minimiza-se por meio de $\mathrm{d}E/\mathrm{d}\alpha = 0$. Para o hélio com carga nuclear blindada $Z_{\text{eff}}^* = Z - \frac{5}{16} = \frac{27}{16}$, isso fornece $E_0 \le -77.5\,\mathrm{eV}$ (dentro de $1.9\%$ do valor experimental).

## Limites para estados excitados e matrizes de Rayleigh-Ritz em subespaços

Qualquer estado de teste estritamente ortogonal a $|E_0\rangle$ (como um estado de paridade ímpar em um poço simétrico) obedece a $E[\psi] \ge E_1$. A minimização sobre combinações lineares $\sum_{i=1}^M c_i|\phi_i\rangle$ resolve o problema de autovalor generalizado $\mathbf{H}\mathbf{c} = E\mathbf{S}\mathbf{c}$, cuja $k$-ésima raiz limita $E_k$ por cima.

## Definição

Para um hamiltoniano hermitiano $\hat{H}$ limitado inferiormente com energia do estado fundamental $E_0$ ($\mathrm{J}$ ou $\mathrm{eV}$) e estado de teste não nulo $|\psi\rangle$ em seu domínio:
$$E[\psi] = \frac{\langle\psi|\hat{H}|\psi\rangle}{\langle\psi|\psi\rangle} \ge E_0, \qquad \left.\frac{\partial E(\alpha)}{\partial\alpha_j}\right|_{\alpha = \alpha^*} = 0 \implies E_0 \le E(\alpha^*).$$

## Dedução

Expandindo o estado normalizado $|\psi\rangle = \sum c_n|n\rangle$ nos autovetores exatos ($E_0 \le E_1 \le \dots$), obtém-se $\langle\psi|\hat{H}|\psi\rangle - E_0 = \sum_{n\ge 1} |c_n|^2(E_n - E_0) \ge 0$. Para $|\psi\rangle = (|0\rangle + \epsilon|\delta\rangle)/\sqrt{1 + \epsilon^2}$ ($\langle 0|\delta\rangle = 0$),
$$E[\psi] = E_0 + \epsilon^2(\langle\delta|\hat{H}|\delta\rangle - E_0) + \mathcal{O}(\epsilon^4),$$
o que prova um erro de energia de $\mathcal{O}(\epsilon^2)$ a partir de um estado de teste de $\mathcal{O}(\epsilon)$.

## Exemplo resolvido

Estime $E_0$ de $V(x) = \lambda x^4$ por meio da gaussiana $\psi(x;\alpha) = (2\alpha/\pi)^{1/4}e^{-\alpha x^2}$ ($\langle T\rangle = \frac{\hbar^2}{2m}\alpha$, $\langle x^4\rangle = \frac{3}{16\alpha^2}$) para $\hbar^2/(2m) = 2.0\,\mathrm{eV\cdot nm^2}$ e $\lambda = \frac{16}{3}\,\mathrm{eV/nm^4}$.

1. $E(\alpha) = 2.0\alpha + 1.0\alpha^{-2}\,\mathrm{eV}$; impondo $\mathrm{d}E/\mathrm{d}\alpha = 2 - 2\alpha^{-3} = 0$, obtém-se $\alpha^* = 1.0\,\mathrm{nm^{-2}}$ ($E''(1) = 6 > 0$).
2. Limite superior: $E(\alpha^*) = 3.0\,\mathrm{eV} \ge E_0$ (satisfazendo o virial quártico $\langle T\rangle = 2\langle V\rangle$).

## Casos limites e validade

Quando a família de teste inclui o verdadeiro estado fundamental (gaussiana para o oscilador harmônico quântico ou $e^{-\alpha r}$ para o hidrogênio), $E(\alpha^*) = E_0$ é exato. Funções de teste que violam as condições de contorno ou contêm descontinuidades de inclinação não compensadas ficam fora do domínio de $\hat{H}$ e podem produzir estimativas inválidas abaixo de $E_0$. O método fornece apenas um limite superior, não um limite inferior.

### Erro comum

Os estudantes frequentemente omitem o denominador de normalização $\langle\psi|\psi\rangle$ ou aplicam o método a estados excitados sem impor ortogonalidade a todos os autovetores de energia inferior. Divida sempre por $\langle\psi|\psi\rangle$ e verifique a continuidade nas fronteiras.

## Conceitos relacionados

Esta aula baseia-se em operadores hermitianos e medição espectral e em problemas de otimização. Ela se conecta diretamente ao princípio min-max de Courant-Fischer para autovalores.
