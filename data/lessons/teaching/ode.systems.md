# Sistemas de Equações Diferenciais

Um sistema de EDOs lineares de primeira ordem tem a forma:

$$x_1' = a_{11}x_1 + a_{12}x_2 + \cdots + a_{1n}x_n + f_1(t)$$
$$x_2' = a_{21}x_1 + a_{22}x_2 + \cdots + a_{2n}x_n + f_2(t)$$
$$\vdots$$
$$x_n' = a_{n1}x_1 + a_{n2}x_2 + \cdots + a_{nn}x_n + f_n(t)$$

Na forma matricial: $\mathbf{x}' = A\mathbf{x} + \mathbf{f}(t)$

## Sistemas Homogêneos ($\mathbf{f} = 0$)

Suponha soluções da forma $\mathbf{x} = \mathbf{v}e^{\lambda t}$.

Substituindo: $A\mathbf{v} = \lambda\mathbf{v}$, logo $\lambda$ é um autovalor e $\mathbf{v}$ um autovetor de $A$.

**Caso 1: Autovalores reais distintos**
Solução geral: $\mathbf{x} = C_1\mathbf{v}_1 e^{\lambda_1 t} + C_2\mathbf{v}_2 e^{\lambda_2 t}$

**Exemplo 1:** Resolva $\mathbf{x}' = \begin{pmatrix} 3 & 1 \\ 1 & 3 \end{pmatrix} \mathbf{x}$.

Autovalores: $\det(A - \lambda I) = (3-\lambda)^2 - 1 = \lambda^2 - 6\lambda + 8 = 0$
$\lambda_1 = 4$, $\lambda_2 = 2$

Autovetores:
$\lambda = 4$: $(A - 4I)\mathbf{v} = 0$, $\begin{pmatrix} -1 & 1 \\ 1 & -1 \end{pmatrix}\mathbf{v} = 0$, $\mathbf{v}_1 = \begin{pmatrix} 1 \\ 1 \end{pmatrix}$
$\lambda = 2$: $(A - 2I)\mathbf{v} = 0$, $\begin{pmatrix} 1 & 1 \\ 1 & 1 \end{pmatrix}\mathbf{v} = 0$, $\mathbf{v}_2 = \begin{pmatrix} 1 \\ -1 \end{pmatrix}$

Solução: $\mathbf{x} = C_1\begin{pmatrix} 1 \\ 1 \end{pmatrix}e^{4t} + C_2\begin{pmatrix} 1 \\ -1 \end{pmatrix}e^{2t}$

**Caso 2: Autovalores complexos** $\lambda = a \pm bi$
A solução real usa $e^{at}(\cos bt + i\sin bt)$.

**Caso 3: Autovalores repetidos**
São necessários autovetores generalizados para uma segunda solução independente.

## Sistemas Não Homogêneos

Use a variação dos parâmetros:
$$\mathbf{x}(t) = X(t)X^{-1}(0)\mathbf{x}_0 + X(t)\int_0^t X^{-1}(s)\mathbf{f}(s) ds$$
onde $X(t)$ é uma matriz fundamental cujas colunas são soluções do sistema homogêneo.
