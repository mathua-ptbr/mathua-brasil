# Osciladores acoplados e modos normais

Conecte dois pêndulos com uma mola leve e afaste um deles: ele oscila por alguns ciclos, desacelera até parar completamente enquanto sua energia se transfere para o segundo pêndulo, e então retoma a energia de volta em batimentos fascinantes! Embora as coordenadas individuais pareçam complicadas, todo sistema linear acoplado se decompõe em um conjunto de movimentos coletivos independentes chamados modos normais, nos quais cada massa oscila senoidalmente com uma frequência normal compartilhada e razões de amplitude fixas.

## Definição

Para $N$ massas acopladas com vetor de deslocamento $\mathbf{x} = (x_1, \dots, x_N)^T$ ($\text{m}$), matriz de massa simétrica definida positiva $\mathbf{M}$ ($\text{kg}$) e matriz de rigidez simétrica $\mathbf{K}$ ($\text{N/m}$), as equações de movimento linearizadas são $\mathbf{M}\ddot{\mathbf{x}} + \mathbf{K}\mathbf{x} = \mathbf{0}$. Tentando um modo normal $\mathbf{x}(t) = \mathbf{a}\cos(\omega t + \phi)$, obtém-se o problema de autovalores generalizado
$$(\mathbf{K} - \omega^2\mathbf{M})\mathbf{a} = \mathbf{0}, \qquad \det(\mathbf{K} - \omega^2\mathbf{M}) = 0.$$
Cada autovalor $\omega_\alpha^2 \ge 0$ fornece uma frequência normal $\omega_\alpha$ ($\text{rad/s}$), e seu autovetor $\mathbf{a}_\alpha$ especifica os deslocamentos relativos no modo $\alpha$.

## Oscilador acoplado simétrico de duas massas

Duas massas idênticas $m$ conectadas a paredes fixas por molas externas $k$ e entre si por uma mola de acoplamento central $k_c$ obedecem a $m\ddot{x}_1 = -kx_1 - k_c(x_1 - x_2)$ e $m\ddot{x}_2 = -kx_2 - k_c(x_2 - x_1)$. Somando e subtraindo, o sistema se desacopla em dois modos normais:
- Modo simétrico em fase ($x_1 = x_2$, mola central não distendida): $\omega_1 = \sqrt{k/m}$.
- Modo antissimétrico em oposição de fase ($x_1 = -x_2$, mola central duplamente comprimida): $\omega_2 = \sqrt{(k + 2k_c)/m}$.

## Coordenadas normais, superposição e frequência de batimento

Definindo as coordenadas normais $q_1 = (x_1 + x_2)/\sqrt{2}$ e $q_2 = (x_1 - x_2)/\sqrt{2}$, o sistema acoplado se transforma em dois osciladores unidimensionais desacoplados: $\ddot{q}_1 + \omega_1^2 q_1 = 0$ e $\ddot{q}_2 + \omega_2^2 q_2 = 0$. Liberar a massa 1 a partir de $x_1(0) = A, x_2(0) = 0$ excita ambos os modos igualmente, produzindo batimentos de troca de energia com frequência de batimento da envoltória $\omega_{\text{beat}} = |\omega_2 - \omega_1|$ (transferência total de energia no tempo $t_{\text{transfer}} = \pi/|\omega_2 - \omega_1|$).

## Modos moleculares livres e translação de frequência zero

Para uma molécula diatômica livre (duas massas $m_1, m_2$ unidas por uma mola $k$ sem paredes), $\det(\mathbf{K} - \omega^2\mathbf{M}) = 0$ fornece um modo de translação rígida de frequência zero ($\omega_1 = 0$, $x_1 = x_2$) e um modo de estiramento interno com massa reduzida $\mu = m_1 m_2/(m_1 + m_2)$:
$$\omega_2 = \sqrt{\frac{k}{\mu}} = \sqrt{k\left(\frac{1}{m_1} + \frac{1}{m_2}\right)}.$$

## Dedução

Para duas massas iguais $m$ com molas de parede $k$ e mola de acoplamento $k_c$, as matrizes são $\mathbf{M} = m\mathbf{1}$ e $\mathbf{K} = \begin{pmatrix} k + k_c & -k_c \\ -k_c & k + k_c \end{pmatrix}$. Impondo $\det(\mathbf{K} - m\omega^2\mathbf{1}) = 0$, obtém-se
$$(k + k_c - m\omega^2)^2 - k_c^2 = 0 \implies k + k_c - m\omega^2 = \pm k_c.$$
Escolhendo $+k_c$, obtém-se $m\omega_1^2 = k$ com autovetor $(1, 1)^T$; escolhendo $-k_c$, obtém-se $m\omega_2^2 = k + 2k_c$ com autovetor $(1, -1)^T$. Como $\mathbf{K}$ é simétrica, autovetores distintos são estritamente ortogonais em relação a $\mathbf{M}$ ($\mathbf{a}_1^T\mathbf{M}\mathbf{a}_2 = 0$).

## Exemplo resolvido

Dois carrinhos idênticos de massa $m = 2\text{ kg}$ estão presos a paredes por molas externas $k = 18\text{ N/m}$ e ligados por uma mola central $k_c = 16\text{ N/m}$. Encontre ambas as frequências normais $\omega_1$ e $\omega_2$ e o tempo de transferência de batimento $t_{\text{transfer}}$ quando um carrinho é afastado e liberado a partir do repouso.

Calcule a frequência do modo simétrico: $\omega_1 = \sqrt{k/m} = \sqrt{18/2} = \sqrt{9} = 3\text{ rad/s}$. Calcule a frequência do modo antissimétrico:
$$\omega_2 = \sqrt{\frac{k + 2k_c}{m}} = \sqrt{\frac{18 + 32}{2}} = \sqrt{25} = 5\text{ rad/s}.$$
A diferença de batimento é $\omega_2 - \omega_1 = 5 - 3 = 2\text{ rad/s}$, então a transferência completa de energia do carrinho 1 para o carrinho 2 ocorre em $t_{\text{transfer}} = \pi/(\omega_2 - \omega_1) = \pi/2 \approx 1,57\text{ s}$. Verificação dimensional: $\sqrt{(\text{N/m})/\text{kg}} = \text{rad/s}$.

## Casos limites e validade

Quando $k_c \to 0$, $\omega_2 \to \omega_1 = \sqrt{k/m}$ e os dois osciladores se tornam independentes (tempo de transferência infinito). Quando $k \to 0$ (sem paredes), $\omega_1 = 0$ (deriva livre do centro de massa) e $\omega_2 = \sqrt{2k_c/m}$ (estiramento livre de duas massas). A superposição de modos normais pressupõe forças restauradoras lineares (pequenas amplitudes) e amortecimento desprezível; acoplamento não linear forte mistura os modos e leva ao compartilhamento de energia (dinâmica de Fermi-Pasta-Ulam-Tsingou).

### Erro comum

Estudantes frequentemente escrevem $\omega_2 = \sqrt{(k + k_c)/m}$ para o modo antissimétrico em vez de $\sqrt{(k + 2k_c)/m}$. Quando a massa 1 se desloca $+a$ e a massa 2 se desloca $-a$, a mola de acoplamento varia de comprimento em $2a$, dobrando sua força restauradora sobre cada massa.

## Conceitos relacionados

Esta aula se baseia em Dinâmica do oscilador harmônico simples e no conceito de Autovalores e autovetores. Ela prepara para Fônons e o modelo de Debye para sólidos e Mecânica lagrangiana para sistemas físicos.
