# Teste de posto de controlabilidade de Kalman e gramiano

A controlabilidade pergunta se a realimentação de estados pode levar todo modo de estado a qualquer valor desejado em tempo finito. A matriz de controlabilidade de Kalman fornece um teste de posto algébrico, enquanto o gramiano de controlabilidade quantifica a energia mínima de entrada necessária. Para sistemas estáveis, o gramiano de horizonte infinito resolve uma equação de Lyapunov.

## Definição

Um par de espaço de estados em tempo contínuo $(A,B)$ é controlável quando, para qualquer estado inicial $x_0$, estado alvo $x_1$ e tempo finito $T>0$, existe uma entrada $u(t)$ em $[0,T]$ que leva o estado de $x_0$ a $x_1$. A matriz de controlabilidade de Kalman é $W_c=[B,AB,\dots,A^{n-1}B]$ e $(A,B)$ é controlável se e somente se $\operatorname{rank}(W_c)=n$. Equivalentemente, o teste PBH exige que nenhum autovetor à esquerda não nulo $w^T$ de $A$ satisfaça $w^TB=0$. O gramiano de controlabilidade de horizonte finito é $W_c(T)=\int_0^T e^{A\tau}BB^Te^{A^T\tau}\,d\tau$, que é positivo definido exatamente quando o par é controlável, e o gramiano de horizonte infinito para $A$ estável resolve $AW_c+W_cA^T+BB^T=0$.

## Teste de posto da matriz de controlabilidade de Kalman

Para dois estados, a matriz de controlabilidade tem duas colunas em blocos $B$ e $AB$. Para $A=\operatorname{diag}(\lambda_1,\lambda_2)$ diagonal e $B=[b_1,b_2]^T$ com autovalores distintos, o determinante de $[B,AB]$ é $b_1b_2(\lambda_2-\lambda_1)$. Uma componente de entrada nula ou um autovalor repetido faz o determinante se anular, alertando o projetista sobre uma direção de controle ausente. Para matrizes triangulares superiores, a fórmula do determinante pode ser calculada diretamente a partir das duas colunas.

## Gramiano de controlabilidade e energia de controle

Para um sistema escalar estável $\dot{x}=-ax+bu$ com $a>0$, o gramiano de horizonte infinito é $W_c=\int_0^{\infty}e^{-a\tau}b^2e^{-a\tau}\,d\tau=b^2/(2a)$. A energia mínima para levar de zero ao estado unitário é $1/W_c$, de modo que um ganho de entrada maior eleva a controlabilidade e reduz a energia necessária. Quando $b=0$, o gramiano é zero e o estado não pode ser influenciado de modo algum.

## Teste PBH por autovetor e perda de modo

O teste PBH conecta a controlabilidade à visibilidade do modo a partir da entrada. Um autovetor à esquerda $w^T$ com $w^TA=\lambda w^T$ e $w^TB=0$ define um modo que não pode ser excitado por nenhuma combinação de entradas. Para sistemas diagonais com autovalores distintos, cada coordenada é um modo, de modo que o modo é controlável exatamente quando sua entrada correspondente é não nula. Autovalores repetidos exigem verificar o posto de $[\lambda I-A,\,B]$ em vez de uma única lista de autovetores.

## Dedução

O critério da matriz de controlabilidade decorre do teorema de Cayley-Hamilton: toda potência $A^k$ para $k\ge n$ é uma combinação linear de $I,A,\dots,A^{n-1}$, de modo que o subespaço alcançável a partir das entradas é gerado pelas colunas de $W_c$. Posto completo $n$ significa que o subespaço alcançável é todo o espaço de estados. A integral do gramiano constrói explicitamente a entrada de norma mínima que atinge um alvo no tempo $T$; a positividade definida decorre porque $v^TW_c(T)v=0$ implica $B^Te^{A^Tt}v=0$ para todo $t$, o que remove a componente ao longo de $v$ do subespaço alcançável. Para $A$ estável, derivar $e^{At}BB^Te^{A^Tt}$ e integrar de zero a infinito fornece a equação de Lyapunov.

## Exemplo resolvido

Para $A=\operatorname{diag}(-1,-3)$ e $B=[2,4]^T$, o determinante de controlabilidade é $2\times4\times(-3-(-1))=8\times(-2)=-16\neq0$, de modo que o par é controlável. Para $A=-4$ e $B=6$, o gramiano escalar é $36/(2\times4)=4,50$. Para o sistema triangular superior $A=\begin{pmatrix}2&3\\0&-1\end{pmatrix}$ e $B=[1,2]^T$, o determinante de controlabilidade é $p(b-a-cp)$ com $p=2$, resultando em $2(-1-2-3\times2)=2(-9)=-18$.

## Contraexemplo

O par diagonal $A=\operatorname{diag}(-1,-2)$ e $B=[1,0]^T$ falha na controlabilidade, ainda que $B$ seja não nulo e $A$ seja estável. O modo associado ao autovalor $-2$ tem autovetor à esquerda $w^T=[0,1]$ satisfazendo $w^TA=-2w^T$ e $w^TB=0$, de modo que não pode ser excitado pela entrada. A matriz de controlabilidade tem colunas $[1,0]^T$ e $[-1,0]^T$, cujo posto é um em vez de dois.

### Erro comum

Erros frequentes incluem construir a matriz de controlabilidade até $A^nB$ em vez de $A^{n-1}B$ e verificar apenas o posto das colunas de $B$ em vez de todas as direções alcançáveis. Outro erro é tratar um determinante não nulo como controlável em vez de não nulo em valor absoluto, ou aplicar a forma PBH simples por autovetor a autovalores repetidos sem verificar o posto de $[\lambda I-A,\,B]$.

## Conceitos relacionados

Esta aula se apoia em Modelos de espaço de estados e resposta pela exponencial de matriz, Transformações de similaridade e formas canônicas controláveis e Equações matriciais de Lyapunov para estabilidade em controle linear. Ela prepara para Teste de posto de observabilidade e dualidade, Realimentação de estados e alocação de polos de Ackermann e Observadores de estado de Luenberger e erro de estimação.
