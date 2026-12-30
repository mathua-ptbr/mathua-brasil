# Conjunto resolvente e resolvente

Para um elemento $a$ de uma álgebra de Banach com unidade, o conjunto resolvente é o conjunto aberto de escalares em que $\lambda1-a$ é invertível, e a função resolvente é a inversa. Fora do espectro, ela é controlada por uma série de Neumann, e suas identidades algébricas impulsionam a teoria espectral.

## Conjunto resolvente e a identidade do resolvente

Seja $\mathbb{A}$ uma álgebra de Banach complexa com unidade e $a\in\mathbb{A}$. O **conjunto resolvente** é $\rho(a)=\{\lambda\in\mathbb{C}:\lambda1-a\in G(\mathbb{A})\}$ e o **resolvente** é $R(\lambda,a)=(\lambda1-a)^{-1}$. Como $G(\mathbb{A})$ é aberto e $\lambda\mapsto\lambda1-a$ é contínua, $\rho(a)$ é aberto.

## Teorema

Para $\lambda,\mu\in\rho(a)$ vale a identidade do resolvente: $R(\lambda,a)-R(\mu,a)=(\mu-\lambda)R(\lambda,a)R(\mu,a)$.

### Esboço da demonstração

**Demonstração:** parta da identidade algébrica $(\lambda1-a)^{-1}[(\mu1-a)-(\lambda1-a)](\mu1-a)^{-1}=(\lambda1-a)^{-1}(\mu-\lambda)1(\mu1-a)^{-1}$ e, em seguida, cancele os resolventes do meio para reescrever o lado esquerdo como $R(\lambda,a)-R(\mu,a)$. A identidade quantifica sobre todos os $\lambda,\mu$ no conjunto resolvente e mostra que resolventes que comutam satisfazem uma lei de diferenças divididas.

## Exemplo resolvido

Para uma matriz triangular superior com entradas diagonais $a$ e $b$, a distância de $\lambda$ ao espectro é $\min(|\lambda-a|,|\lambda-b|)$.

## Cotas para a norma do resolvente longe do espectro

Se $|\lambda|>\|a\|$, o resolvente existe e sua norma satisfaz $\|(\lambda1-a)^{-1}\|\le1/(|\lambda|-\|a\|)$. **Esboço da demonstração:** escreva $\lambda1-a=\lambda(1-\lambda^{-1}a)$ e expanda $(1-\lambda^{-1}a)^{-1}=\sum_{n\ge0}(\lambda^{-1}a)^n$. A série geométrica tem norma no máximo $\sum_{n\ge0}(\|a\|/|\lambda|)^n=1/(1-\|a\|/|\lambda|)$ e, multiplicando por $1/|\lambda|$, obtém-se a cota. Essa estimativa é o núcleo quantitativo da fórmula do raio espectral. Multiplicando por $\|a\|\le r$ obtém-se a cota frequentemente usada $\|a\|\|(\lambda1-a)^{-1}\|\le r/(M-r)$ quando $|\lambda|=M>r$. Com $r=54$ e $M=57$, a cota é $54/(57-54)=18$. A hipótese $M>r$ é essencial: a estimativa é deduzida de $\|\lambda^{-1}a\|<1$ e, na fronteira $M=r$, a série de Neumann pode não convergir.

## Determinantes do resolvente em dimensão finita

Para uma matriz $A$ de dimensão finita, as entradas do resolvente são funções racionais com denominador $\det(\lambda I-A)$, de modo que o espectro é exatamente o conjunto de zeros do polinômio característico. Para uma matriz triangular superior $2\times2$ $A=\begin{pmatrix}a&b\\0&d\end{pmatrix}$, a matriz $\lambda I-A$ é triangular superior com entradas diagonais $\lambda-a$ e $\lambda-d$, logo $\det(\lambda I-A)=(\lambda-a)(\lambda-d)$. Com $a=1$, $d=5$ e $\lambda=3$, esse determinante é $(3-1)(3-5)=2(-2)=-4$. O próprio resolvente é $\begin{pmatrix}1/(\lambda-a)&-b/((\lambda-a)(\lambda-d))\\0&1/(\lambda-d)\end{pmatrix}$ sempre que $\lambda$ for diferente de ambos os autovalores. Essa fórmula explícita permite verificar a identidade do resolvente entrada por entrada e explica por que os polos ocorrem apenas em pontos espectrais.

## Contraexemplo

Seja $A=\operatorname{diag}(2,0)$ em $\mathbb{C}^2$ e tome $\lambda=1$. Então $\|A\|=2$ e $|\lambda|-\|A\|=-1$, de modo que a fórmula $\|(\lambda I-A)^{-1}\|\le1/(|\lambda|-\|A\|)$ daria uma cota superior negativa. No entanto, $I-A=\operatorname{diag}(-1,1)$ é invertível com norma da inversa igual a 1. A desigualdade não é falsa como afirmação sobre esse $\lambda$ porque sua hipótese $|\lambda|>\|A\|$ falha; ela simplesmente não está disponível fora do disco de raio $\|A\|$.

### Erro comum

Supor que a desigualdade do resolvente vale onde quer que o resolvente exista, ou esquecer a condição estrita $|\lambda|>\|a\|$. Além disso, os sinais na identidade do resolvente são fáceis de inverter; teste a fórmula em um escalar $a$, em que $R(\lambda)=1/(\lambda-a)$ fornece imediatamente o sinal correto.

## Conceitos relacionados

Esta aula se apoia em Espectro de um elemento e na série de Neumann em álgebras de Banach. Ela prepara a Fórmula do raio espectral, o Cálculo funcional holomorfo e o teorema espectral baseado no resolvente.
