# Distribuição estável de idades e taxa líquida de reprodução

Uma matriz de Leslie não negativa e primitiva tem um autovalor dominante positivo único e um autovetor positivo. O autovalor dominante fornece o multiplicador assintótico por geração, enquanto a taxa líquida de reprodução $R_0$ mede o número esperado de filhas produzidas por uma recém-nascida ao longo de sua vida. O tempo de geração converte $R_0$ na taxa intrínseca de crescimento, conectando o raciocínio de tábuas de vida de coorte aos modelos matriciais de população.

## Hipóteses do modelo

Para uma matriz de Leslie $L$ com entradas não negativas e um caminho positivo de sobrevivência das classes jovens para as mais velhas, além de alguma reprodução, o teorema de Perron-Frobenius se aplica: existe um autovalor positivo único $\lambda_+$ estritamente maior em módulo que todos os outros autovalores e um autovetor positivo. A taxa líquida de reprodução para uma tábua de vida com duas idades é $R_0=f_1+s_1 f_2$, em que $f_i$ é o número esperado de filhas na classe de idade $i$ e $s_1$ é a sobrevivência da idade 1 para a idade 2. O tempo de geração $T$ é a média de maternidade ponderada pela idade dividida por $R_0$. A taxa intrínseca satisfaz $\lambda_+=e^r$ com $r=\ln\lambda_+$.

## Teorema de Perron-Frobenius para matrizes de Leslie

Para uma matriz não negativa $L$ que é primitiva, ou seja, alguma potência $L^m$ tem todas as entradas positivas, Perron-Frobenius garante um autovalor real positivo único $\lambda_+$ com $\lambda_+>|\lambda_i|$ para todo outro autovalor, um autovetor à direita positivo $\mathbf{v}$ e um autovetor à esquerda positivo $\mathbf{w}$. Biologicamente, o autovetor à direita é a distribuição estável de idades e o autovetor à esquerda fornece os valores reprodutivos. A condição vale para uma matriz de Leslie quando há sobrevivência e reprodução positivas conectando todas as classes, de modo que o grafo da matriz é fortemente conexo e aperiódico. O fator de crescimento de longo prazo da população total é $\lambda_+$, ainda que transientes iniciais possam depender do vetor de idades inicial.

## Taxa líquida de reprodução R0

Para uma tábua de vida com duas idades, a taxa líquida de reprodução é a soma, sobre as idades, da sobrevivência até a idade $x$ multiplicada pela fecundidade na idade $x$: $R_0=\sum_x l_x m_x$. Com $l_1=1$ e $l_2=s_1$, isso dá $R_0=f_1+s_1 f_2$. $R_0$ conta filhas por fêmea recém-nascida ao longo de sua vida, ignorando o momento em que ocorrem. Se $R_0>1$, cada coorte se repõe e se supera; se $R_0<1$, a coorte encolhe; se $R_0=1$, a população é estacionária no longo prazo sob condições constantes. Na matriz de dois estágios, $\det(L)= -f_2 s_1$ e o autovalor positivo satisfaz $\lambda_+^2=f_1\lambda_++f_2 s_1$, que não é igual a $R_0$ em geral, porque $R_0$ ignora o momento da reprodução.

## Tempo de geração e taxa intrínseca de crescimento

O tempo de geração da coorte é $T=\frac{\sum_x x l_x m_x}{\sum_x l_x m_x}$. Para duas idades, isso é $T=\frac{f_1+2s_1 f_2}{f_1+s_1 f_2}$. Se a reprodução ocorre apenas na idade 1, então $T=1$; se apenas na idade 2, então $T=2$. A taxa intrínseca de crescimento em tempo contínuo é $r=\ln\lambda_+$, em que $\lambda_+=\frac{f_1+\sqrt{f_1^2+4f_2 s_1}}{2}$. A relação de Euler-Lotka para idade contínua é $\sum_x l_x m_x e^{-rx}=1$. Uma aproximação comum é $r\approx \ln R_0/T$, que é exata apenas quando toda a reprodução ocorre na mesma idade. Na matriz de duas idades, $r$ é a taxa de crescimento exponencial correspondente ao autovalor discreto.

## Exemplo resolvido

Considere $f_1=2$, $f_2=10$ e $s_1=0.5$. Então $R_0=f_1+s_1 f_2=2+0.5\cdot 10=7$ filhas por recém-nascida. O tempo de geração é $T=(2+2\cdot 0.5\cdot 10)/7=(2+10)/7=12/7\approx 1.714$ gerações. O autovalor dominante resolve $\lambda^2-2\lambda-10\cdot 0.5=0$, logo $\lambda=(2+\sqrt{4+20})/2=(2+\sqrt{24})/2\approx 3.449$. A taxa intrínseca é $r=\ln 3.449\approx 1.238$ por geração. A aproximação $\ln R_0/T=\ln 7/1.714\approx 1.135$ é próxima, mas não igual, porque a reprodução está distribuída em duas idades.

## Contraexemplo e limitações

Perron-Frobenius não se aplica quando a matriz é redutível, por exemplo quando a sobrevivência de uma classe para a seguinte é zero e nenhuma reprodução liga as classes. Nesse caso, classes diferentes podem crescer a taxas diferentes e não existe uma única distribuição estável positiva em todo o espaço. Outra falha é igualar $R_0$ a $\lambda_+$ quando as idades são explícitas; para uma tábua de vida com reprodução tardia, $R_0$ pode exceder um enquanto o crescimento inicial é lento. Por fim, $r\approx \ln R_0/T$ é uma aproximação e pode se afastar substancialmente quando os tempos de geração estão dispersos.

### Erro comum

Os estudantes frequentemente calculam $R_0$ como a soma da primeira linha da matriz de Leslie e omitem a ponderação pela sobrevivência. Também escrevem $\lambda=R_0$ ou $r=R_0-1$ sem verificar o momento da reprodução. Quando solicitados a fornecer a distribuição estável de idades, às vezes relatam as entradas do autovetor como contagens absolutas em vez de frações, embora a escala do autovetor seja arbitrária.

## Conceitos relacionados

Esta aula se baseia em matrizes de Leslie e autovalores. Ela prepara para matrizes de próxima geração em epidemiologia e para a teoria de história de vida.
