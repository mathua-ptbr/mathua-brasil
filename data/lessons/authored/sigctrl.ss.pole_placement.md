# Realimentação de estados e alocação de polos de Ackermann

A realimentação de estados substitui a dinâmica de malha aberta $A$ por $A-BK$ e pode alocar os autovalores de malha fechada quando a planta é controlável. Em coordenadas companheiras, as componentes do ganho correspondem diretamente aos coeficientes do polinômio característico desejado. A fórmula de Ackermann generaliza essa correspondência para realizações controláveis arbitrárias.

## Definição

Para $\dot{x}=Ax+Bu$ com realimentação completa de estados $u=-Kx+r$, a matriz de estados de malha fechada é $A-BK$. A alocação de polos é possível para autovalores desejados reais ou complexos conjugados arbitrários se e somente se o par $(A,B)$ for controlável. Para um polinômio característico mônico desejado $\phi(s)=s^n+d_{n-1}s^{n-1}+\cdots+d_0$, a fórmula de Ackermann fornece $K=[0,\cdots,0,1]W_c^{-1}\phi(A)$ onde $W_c=[B,AB,\dots,A^{n-1}B]$. Para o caso escalar $\dot{x}=-ax+bu$, alocar o polo em $s=-p$ exige $k=(p-a)/b$. Para um par companheiro controlável com polinômio característico $s^2+a_1s+a_0$, polos desejados em $-p_1$ e $-p_2$ fornecem $k_1=p_1p_2-a_0$ e $k_2=p_1+p_2-a_1$.

## Ganho escalar de realimentação proporcional de estados

Com $\dot{x}=-ax+bu$ e $u=-kx$, a equação de malha fechada é $\dot{x}=-(a+bk)x$. Igualar à taxa de decaimento desejada $p$ exige $a+bk=p$, logo $k=(p-a)/b$. Um ganho de entrada nulo $b$ torna a alocação impossível, a menos que o polo desejado já seja igual ao polo de malha aberta. Um $k$ positivo aumenta o decaimento quando $a$ e $b$ têm o mesmo sinal; um $k$ negativo reduz o decaimento ou desestabiliza se o sinal for escolhido sem verificar a controlabilidade.

## Correspondência de coordenadas na forma companheira

Para $A=\begin{pmatrix}0&1\\-a_0&-a_1\end{pmatrix}$ e $B=[0,1]^T$, aplicar $u=-k_1x_1-k_2x_2$ altera a última linha para $[-a_0-k_1,-a_1-k_2]$. O polinômio característico de malha fechada é $s^2+(a_1+k_2)s+(a_0+k_1)$. Igualando ao polinômio desejado $(s+p_1)(s+p_2)=s^2+(p_1+p_2)s+p_1p_2$, obtém-se $k_1=p_1p_2-a_0$ e $k_2=p_1+p_2-a_1$. Cada ganho controla diretamente um coeficiente nessa forma canônica.

## Fórmula de Ackermann e limites da alocação

Para uma realização geral controlável de entrada única, a fórmula de Ackermann $K=[0,\cdots,0,1]W_c^{-1}\phi(A)$ produz o ganho único que atinge o polinômio característico desejado. A fórmula exige a inversa da matriz de controlabilidade, que existe apenas para pares controláveis. Ganhos muito grandes podem alocar polos bem à esquerda, mas também amplificam o ruído de medição, saturam atuadores e tornam a malha fechada sensível a erros de modelo, de modo que as localizações dos polos devem equilibrar velocidade e esforço de controle.

## Dedução

O polinômio característico de malha fechada é $\det(sI-(A-BK))$. Substituir a forma companheira torna $A-BK$ companheira com os coeficientes da última linha deslocados pelos ganhos, de modo que a comparação de polinômios fornece $k_1$ e $k_2$ imediatamente. Para um par geral, o teorema de Cayley-Hamilton permite escrever $\phi(A)=A^n+d_{n-1}A^{n-1}+\cdots+d_0I$ como combinação linear das colunas da matriz de controlabilidade e das potências de $A$ além de $n-1$. Resolver para o vetor linha que desloca essas combinações fornece a fórmula de Ackermann; a controlabilidade garante que $W_c$ é invertível.

## Exemplo resolvido

Para uma planta escalar $\dot{x}=-2x+4u$ com realimentação $u=-kx$, alocar o polo de malha fechada em $s=-10$ exige $-(2+4k)=-10$, logo $k=(10-2)/4=2,00$. Para o par companheiro com $A=\begin{pmatrix}0&1\\-3&-2\end{pmatrix}$ e polos desejados em $-2$ e $-5$, os ganhos são $k_1=2\times5-3=7$ e $k_2=2+5-2=5$, resultando no polinômio característico $s^2+7s+10$.

## Contraexemplo

A alocação de polos não pode mover um modo não controlável. Tome $A=\operatorname{diag}(-1,-2)$ e $B=[1,0]^T$ com realimentação $K=[k_1,k_2]$. Então $A-BK=\begin{pmatrix}-1-k_1&-k_2\\0&-2\end{pmatrix}$, que permanece triangular superior com entrada diagonal $-2$ independentemente dos ganhos. O polo de malha fechada em $-2$ fica fixo para sempre, de modo que pedir ambos os polos em $-10$ não tem solução, ainda que a fórmula do ganho escalar possa parecer permitir números arbitrários.

### Erro comum

Um erro comum é usar a fórmula de Ackermann em um par não controlável ou mal condicionado sem verificar o posto de $W_c$, produzindo ganhos enormes ou indefinidos. Outro é confundir $u=-Kx$ com $u=+Kx$, o que muda o sinal do polinômio característico de $A-BK$ para $A+BK$. Por fim, polos desejados muito rápidos não são automaticamente melhores: eles exigem alto esforço de controle e podem amplificar dinâmicas não modeladas.

## Conceitos relacionados

Esta aula se apoia no teste de posto de controlabilidade de Kalman e em Gramiano e transformações de similaridade e formas canônicas controláveis. Ela prepara Observadores de estado de Luenberger e erro de estimação, Realimentação de saída e o princípio da separação e Filtragem de Kalman-Bucy, LQG e robustez H-infinito.
