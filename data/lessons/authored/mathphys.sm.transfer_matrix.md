# Solução por matriz de transferência do modelo de Ising unidimensional

Calcular diretamente uma função de partição de $N$ spins exige somar $2^N$ termos — inviável mesmo para $N = 100$. Em uma dimensão, porém, cada spin interage apenas com seus vizinhos imediatos, de modo que a soma sobre as configurações de spin se fatoriza na $N$-ésima potência de uma pequena **matriz de transferência** $T$ positiva $2 \times 2$. Diagonalizar $T$ fornece a função de partição exata $Z_N = \lambda_+^N + \lambda_-^N$ em forma fechada para todo $N$, calcula o comprimento de correlação exato $\xi = 1/\ln(\lambda_+/\lambda_-)$ e entrega uma prova matemática imediata de que o modelo de Ising unidimensional de alcance finito **não possui transição de fase** a nenhuma temperatura positiva!

## Construção da matriz de transferência 2x2

Considere $N$ spins de Ising $\sigma_1, \dots, \sigma_N \in \{-1, +1\}$ em um anel periódico ($\sigma_{N+1} \equiv \sigma_1$) com hamiltoniana $H_N(\sigma) = -J\sum_{i=1}^N \sigma_i\sigma_{i+1} - h\sum_{i=1}^N \sigma_i$. Simetrizando o campo magnético em cada ligação, escreve-se $e^{-\beta H_N(\sigma)} = \prod_{i=1}^N T_{\sigma_i, \sigma_{i+1}}$, em que a **matriz de transferência** simétrica $2 \times 2$ (indexada por $+1, -1$) é
$$T = \begin{pmatrix} e^{\beta(J + h)} & e^{-\beta J} \\ e^{-\beta J} & e^{\beta(J - h)} \end{pmatrix}.$$
Somar sobre $\sigma_1, \dots, \sigma_N$ realiza $N$ multiplicações de matrizes e fecha o ciclo pelo traço:
$$Z_N^{\mathrm{per}}(\beta, h) = \operatorname{Tr}(T^N) = \lambda_+^N + \lambda_-^N.$$

## Autovalores exatos e analiticidade da energia livre

Como $T$ é uma matriz simétrica real com entradas estritamente positivas, o **teorema de Perron-Frobenius** garante um autovalor dominante estritamente maior $\lambda_+ > |\lambda_-| \ge 0$ para todo $\beta > 0$ finito e $h \in \mathbb{R}$! Resolvendo explicitamente $\det(T - \lambda I) = 0$, obtém-se
$$\lambda_{\pm} = e^{\beta J}\cosh(\beta h) \pm \sqrt{e^{2\beta J}\sinh^2(\beta h) + e^{-2\beta J}}.$$
No limite termodinâmico $N \to \infty$, o termo subdominante $(\lambda_-/\lambda_+)^N \to 0$ exponencialmente rápido, o que fornece a pressão exata $\psi(\beta, h) = \lim_{N \to \infty}\frac{1}{N}\ln(\lambda_+^N + \lambda_-^N) = \ln\lambda_+$. Com campo nulo $h = 0$, $\lambda_+ = 2\cosh(\beta J)$ e $\lambda_- = 2\sinh(\beta J)$. Como a expressão dentro da raiz quadrada $e^{2\beta J}\sinh^2(\beta h) + e^{-2\beta J} \ge e^{-2\beta J} > 0$ nunca se anula para nenhum $\beta > 0$ finito, $\lambda_+(\beta, h)$ é **real-analítica em toda parte**, o que prova a ausência de transições de fase para $T > 0$!

## Correlações de spin e comprimento de correlação exponencial

Usando a base de autovetores de $T$, a função de correlação de dois pontos com campo nulo $h = 0$ no anel periódico resulta exatamente em $\langle \sigma_1 \sigma_{1+r} \rangle_N = \frac{\lambda_+^{N-r}\lambda_-^r + \lambda_-^{N-r}\lambda_+^r}{\lambda_+^N + \lambda_-^N}$. Tomando $N \to \infty$, obtém-se o decaimento exponencial puro
$$\langle \sigma_0 \sigma_r \rangle = \left(\frac{\lambda_-}{\lambda_+}\right)^{|r|} = \bigl(\tanh(\beta J)\bigr)^{|r|} = e^{-|r|/\xi}, \qquad \xi(\beta) = \frac{1}{\ln(\lambda_+/\lambda_-)} = -\frac{1}{\ln\tanh(\beta J)}.$$
Quando $\beta \to \infty$ ($T \to 0$), $\xi(\beta) \sim \frac{1}{2}e^{2\beta J}$ diverge — mostrando que $T = 0$ é o ponto crítico de temperatura zero da cadeia de Ising unidimensional.

## Definição

Para o anel de Ising unidimensional com interação entre primeiros vizinhos de comprimento $N$ à temperatura inversa $\beta > 0$, acoplamento $J$ e campo $h$, a **matriz de transferência** é a matriz positiva simétrica $2 \times 2$
$$T = \begin{pmatrix} e^{\beta(J + h)} & e^{-\beta J} \\ e^{-\beta J} & e^{\beta(J - h)} \end{pmatrix},$$
com autovalores $\lambda_+ > |\lambda_-|$. O **comprimento de correlação** (para $J > 0$) é $\xi = 1/\ln(\lambda_+ / |\lambda_-|)$.

## Teorema

**Solução exata e ausência de transições de fase em 1D.** Para o modelo de Ising unidimensional com interação entre primeiros vizinhos, para qualquer $\beta > 0$ e $h \in \mathbb{R}$:
1. $Z_N^{\mathrm{per}}(\beta, h) = \operatorname{Tr}(T^N) = \lambda_+^N + \lambda_-^N$;
2. A pressão limite $\psi(\beta, h) = \ln\lambda_+(\beta, h)$ é real-analítica em $(0, \infty) \times \mathbb{R}$;
3. Com $h = 0$, a magnetização no volume infinito se anula ($\langle \sigma_0 \rangle = 0$) e $\langle \sigma_0 \sigma_r \rangle = (\tanh(\beta J))^{|r|} \to 0$ exponencialmente quando $|r| \to \infty$.

## Prova

Para (1), expanda $\operatorname{Tr}(T^N) = \sum_{\sigma_1, \dots, \sigma_N \in \{\pm 1\}} T_{\sigma_1\sigma_2} T_{\sigma_2\sigma_3}\cdots T_{\sigma_N\sigma_1}$. Como $T_{\sigma\tau} = \exp(\beta J \sigma\tau + \frac{\beta h}{2}(\sigma + \tau))$, o produto é igual a $\exp\bigl(\beta J\sum_{i=1}^N \sigma_i\sigma_{i+1} + \beta h\sum_{i=1}^N \sigma_i\bigr) = e^{-\beta H_N^{\mathrm{per}}(\sigma)}$. Como $T$ é simétrica real, ela se diagonaliza como $T = O\operatorname{diag}(\lambda_+, \lambda_-)O^T$, logo $\operatorname{Tr}(T^N) = \lambda_+^N + \lambda_-^N$.

Para (2), calcule o polinômio característico $\lambda^2 - \operatorname{Tr}(T)\lambda + \det(T) = 0$ com $\operatorname{Tr}(T) = 2e^{\beta J}\cosh(\beta h)$ e $\det(T) = e^{2\beta J} - e^{-2\beta J} = 2\sinh(2\beta J)$. A fórmula quadrática fornece
$$\lambda_{\pm} = e^{\beta J}\cosh(\beta h) \pm \sqrt{e^{2\beta J}\cosh^2(\beta h) - e^{2\beta J} + e^{-2\beta J}} = e^{\beta J}\cosh(\beta h) \pm \sqrt{e^{2\beta J}\sinh^2(\beta h) + e^{-2\beta J}}.$$
Como $e^{-2\beta J} > 0$ para todo $\beta > 0$ finito, o discriminante é estritamente positivo, de modo que $\lambda_+ > |\lambda_-|$ estritamente e $\lambda_+$ é uma função real-analítica de $(\beta, h)$. Dividindo $\ln Z_N = N\ln\lambda_+ + \ln(1 + (\lambda_-/\lambda_+)^N)$ por $N$ e tomando $N \to \infty$, obtém-se $\psi(\beta, h) = \ln\lambda_+$, que é real-analítica em toda parte de $(0, \infty) \times \mathbb{R}$.

Para (3), com $h = 0$, $T$ tem autovetores ortonormais $v_+ = \frac{1}{\sqrt{2}}(1, 1)^T$ e $v_- = \frac{1}{\sqrt{2}}(1, -1)^T$; o operador de Pauli $\Sigma = \operatorname{diag}(1, -1)$ os troca ($\Sigma v_+ = v_-$). Portanto,
$$\langle \sigma_1 \sigma_{1+r} \rangle_N = \frac{\operatorname{Tr}(\Sigma T^r \Sigma T^{N-r})}{\operatorname{Tr}(T^N)} = \frac{\lambda_-^r \lambda_+^{N-r} + \lambda_+^r \lambda_-^{N-r}}{\lambda_+^N + \lambda_-^N} \xrightarrow{N \to \infty} \left(\frac{\lambda_-}{\lambda_+}\right)^r = \bigl(\tanh(\beta J)\bigr)^r.$$
Além disso, $\frac{\partial \psi}{\partial (\beta h)}\big|_{h=0} = \frac{e^{\beta J}\sinh(0)}{\lambda_+(\beta, 0)} = 0$, logo não há magnetização espontânea para nenhum $T > 0$.

## Exemplo resolvido

Considere uma cadeia de Ising unidimensional periódica de $N = 4$ spins com $h = 0$ e $\beta J = \ln 2$ (de modo que $e^{\beta J} = 2$ e $e^{-\beta J} = 1/2$). A matriz de transferência é
$$T = \begin{pmatrix} 2 & 1/2 \\ 1/2 & 2 \end{pmatrix}.$$
Seus autovalores são $\lambda_+ = 2 + 1/2 = 2,5$ e $\lambda_- = 2 - 1/2 = 1,5$. A função de partição periódica exata é
$$Z_4^{\mathrm{per}} = \lambda_+^4 + \lambda_-^4 = (2,5)^4 + (1,5)^4 = 39,0625 + 5,0625 = 44,125.$$
A razão é $\tanh(\ln 2) = \frac{\lambda_-}{\lambda_+} = \frac{1,5}{2,5} = 0,6$, logo, na cadeia infinita, a correlação à distância 3 é $\langle \sigma_0 \sigma_3 \rangle = (0,6)^3 = 0,216$.

## Contraexemplo

A **ausência de transição de fase** em 1D depende criticamente de interações de **alcance finito** (que mantêm a matriz de transferência de dimensão finita e estritamente positiva). Se adicionarmos uma interação ferromagnética de par de **alcance longo** $J(r) = r^{-\alpha}$ com $1 < \alpha \le 2$ (modelo de Ising unidimensional de alcance longo de Dyson, 1969), a interação não pode ser codificada em nenhuma matriz de transferência de dimensão finita; Dyson provou que a cadeia unidimensional **sofre sim uma transição de fase ferromagnética genuína** com magnetização espontânea $m^*(\beta) > 0$ a baixas temperaturas! Por outro lado, em $T = 0$ ($\beta = \infty$), a entrada fora da diagonal $e^{-\beta J} \to 0$ perde a positividade estrita, $\lambda_-/\lambda_+ \to 1$ e a unicidade de Perron-Frobenius se rompe.

### Erro comum

Estudantes frequentemente confundem a função de partição periódica $Z_N^{\mathrm{per}} = \lambda_+^N + \lambda_-^N$ com a função de partição de cadeia aberta (fronteira livre) $Z_N^{\mathrm{free}} = 2(2\cosh(\beta J))^{N-1}$ com $h = 0$. Em uma cadeia aberta há apenas $N - 1$ ligações (não $N$), de modo que $Z_N^{\mathrm{free}} = \langle \mathbf{1}, T^{N-1}\mathbf{1} \rangle$ não tem termo $\lambda_-^{N-1}$ com $h = 0$, pois $\mathbf{1} = (1, 1)^T$ está puramente ao longo do autovetor $v_+$; ambas ainda fornecem exatamente o mesmo limite termodinâmico $\psi = \ln\lambda_+$.

## Conceitos relacionados

Esta aula se baseia em Modelos de spin em rede e medidas de Gibbs em volume finito e em Diagonalização de matrizes. Ela fornece a base para o Argumento de contorno de Peierls para a transição de fase do Ising 2D e para o Grupo de renormalização no espaço real e coarse graining.
