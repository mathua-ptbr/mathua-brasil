# Teste de posto de observabilidade e dualidade

A observabilidade pergunta se o estado interno de um sistema linear pode ser reconstruído a partir de um registro finito de saídas. A matriz de observabilidade empilha a saída e suas derivadas ou deslocamentos para formar um teste de posto algébrico. A dualidade relaciona a observabilidade de $(A,C)$ à controlabilidade de $(A^T,C^T)$, de modo que as duas teorias compartilham todas as fórmulas principais.

## Definição

Um par $(A,C)$ é observável quando o conhecimento da saída $y(t)=Cx(t)$ mais a entrada em um intervalo finito determina o estado inicial de forma única. A matriz de observabilidade é $O=\begin{pmatrix}C\\ CA\\ \vdots\\ CA^{n-1}\end{pmatrix}$ e o sistema é observável se e somente se $\operatorname{rank}(O)=n$. O subespaço não observável é o núcleo de $O$. O sistema dual tem matriz de estado $A^T$ e matriz de entrada $C^T$, e a observabilidade de $(A,C)$ é igual à controlabilidade de $(A^T,C^T)$. A gramiana de observabilidade $W_o=\int_0^{\infty}e^{A^Tt}C^TCe^{At}\,dt$ é positiva definida exatamente quando o par é observável para $A$ estável e satisfaz $A^TW_o+W_oA+C^TC=0$.

## Teste de posto da matriz de observabilidade

Para dois estados com $A=\operatorname{diag}(\lambda_1,\lambda_2)$ diagonal e linha de saída $C=[c_1,c_2]$, a matriz de observabilidade tem linhas $[c_1,c_2]$ e $[c_1\lambda_1,c_2\lambda_2]$. Seu determinante é $c_1c_2(\lambda_2-\lambda_1)$. Ambos os pesos de saída devem ser não nulos para observar ambos os modos quando os autovalores são distintos. Para matrizes triangulares inferiores, o determinante pode ser lido a partir das duas linhas após multiplicar $CA$.

## Gramiana de observabilidade e dualidade

Para um sistema escalar estável $\dot{x}=-ax$ com medição $y=cx$ e $a>0$, a gramiana de observabilidade é $W_o=\int_0^{\infty}e^{-a t}c^2e^{-a t}\,dt=c^2/(2a)$, a mesma fórmula da gramiana de controlabilidade com $B$ substituído por $C$. De modo mais geral, transpor $(A,C)$ transforma a equação da gramiana de observabilidade na equação de controlabilidade do par dual. Um ganho de medição mais forte melhora a observabilidade e reduz o efeito da incerteza do estado inicial.

## Modos não observáveis e estados ocultos

Uma direção de estado é não observável quando produz saída nula para todo o tempo. Para sistemas com diagonal de autovalores distintos, um modo é oculto exatamente quando seu peso de saída é zero. O teste de observabilidade PBH afirma que nenhum autovetor à direita não nulo $v$ de $A$ satisfaz $Cv=0$. A dimensão do subespaço não observável é igual a $n-\operatorname{rank}(O)$ e essas direções ocultas não aparecem na função de transferência de entrada-saída, embora possam afetar a evolução do estado interno.

## Dedução

Derive a saída sucessivamente: $y=Cx$, $\dot{y}=CAx$ e, em geral, a $k$-ésima derivada envolve $CA^k$ para dinâmica autônoma. A matriz empilhada $O$ mapeia o estado inicial para o vetor da saída e suas primeiras $n-1$ derivadas; a unicidade da reconstrução exige que $O$ tenha núcleo trivial, portanto posto coluna completo $n$ pelo teorema de Cayley-Hamilton. A dualidade segue substituindo $(A,B)$ por $(A^T,C^T)$ na matriz de controlabilidade: a transposta da matriz de observabilidade é a matriz de controlabilidade do par dual, de modo que os postos coincidem. A equação da gramiana segue da integração da derivada de $e^{A^Tt}C^TCe^{At}$.

## Exemplo resolvido

Para $A=\operatorname{diag}(-1,-3)$ e $C=[2,4]$, o determinante de observabilidade é $2\times4\times(-3-(-1))=8(-2)=-16\neq0$, logo o par é observável. Para $A=-4$ e $C=6$, a gramiana de observabilidade é $36/(2\times4)=4,50$. Para $A=\begin{pmatrix}2&0\\3&-1\end{pmatrix}$ e $C=[1,2]$, o determinante de $[C;CA]$ é $q[p(b-a)-qc]$ com $p=1$, $q=2$, $a=2$, $b=-1$ e $c=3$, resultando em $2[1(-1-2)-2\times3]=2(-3-6)=-18$.

## Contraexemplo

Tome $A=\operatorname{diag}(-1,-2)$ e $C=[1,0]$. O segundo estado nunca aparece na saída porque $C[0,1]^T=0$ e $CA=[-1,0]$ também tem segunda componente nula. A matriz de observabilidade tem linhas $[1,0]$ e $[-1,0]$, posto um. O estado inicial $x(0)=[0,1]^T$ produz saída identicamente nula para todo o tempo e não pode ser reconstruído a partir das medições.

### Erro comum

Erros comuns são usar $C$ sozinho em vez de empilhar $CA,CA^2,\dots$ e escrever $CA$ com a ordem de multiplicação errada, o que altera o teste de posto para sistemas não diagonais. Outro erro é esquecer a correspondência de dualidade: a observabilidade de $(A,C)$ é a controlabilidade de $(A^T,C^T)$, e não de $(A,C^T)$ ou $(A^T,C)$.

## Conceitos relacionados

Esta aula se apoia no teste de posto de controlabilidade de Kalman e na gramiana. Ela prepara Realizações mínimas e decomposição de Kalman, Observadores de estado de Luenberger e erro de estimação e Realimentação de saída e o princípio da separação.
