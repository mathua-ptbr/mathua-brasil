# Dinâmica da matriz de Leslie com estrutura etária

A estrutura etária importa porque indivíduos de idades diferentes sobrevivem e se reproduzem de maneiras diferentes. Uma matriz de Leslie projeta um vetor de contagens por classe de idade um passo no tempo, combinando fecundidades específicas por idade na primeira linha com probabilidades de sobrevivência específicas por idade na subdiagonal. O autovalor dominante fornece o fator de crescimento de longo prazo e seu autovetor fornece a distribuição etária estável.

## Hipóteses do modelo

Para uma população com $k$ classes de idade discretas, seja $\mathbf{n}_t=(n_{1,t},\dots,n_{k,t})^T$ em que $n_{i,t}$ conta as fêmeas na classe de idade $i$. A matriz de Leslie $L$ tem primeira linha $(f_1,\dots,f_k)$ de fecundidades específicas por idade, entradas na subdiagonal $s_i\in[0,1]$ dando a sobrevivência da idade $i$ para a idade $i+1$ e zeros nas demais posições. A projeção é $\mathbf{n}_{t+1}=L\mathbf{n}_t$. Apenas as fêmeas são modeladas, os passos de tempo coincidem com a largura da classe de idade e a sobrevivência e a fecundidade são constantes. Uma matriz de dois estágios é $L=\begin{pmatrix}f_1&f_2\\s_1&0\end{pmatrix}$.

## Construção da matriz de Leslie

Para duas classes de idade a projeção é $n_{1,t+1}=f_1 n_{1,t}+f_2 n_{2,t}$ e $n_{2,t+1}=s_1 n_{1,t}$. Escrito na forma matricial, isso é $\begin{pmatrix}n_{1,t+1}\\n_{2,t+1}\end{pmatrix}=\begin{pmatrix}f_1&f_2\\s_1&0\end{pmatrix}\begin{pmatrix}n_{1,t}\\n_{2,t}\end{pmatrix}$. A população total seguinte é $n_{1,t+1}+n_{2,t+1}=f_1 n_{1,t}+f_2 n_{2,t}+s_1 n_{1,t}$. Uma probabilidade de sobrevivência deve satisfazer $0\le s_1\le 1$ e as fecundidades devem ser não negativas. Se uma classe não tem reprodução nem sobrevivência proveniente da classe anterior, ela se torna transitoriamente vazia sob projeção repetida.

## Autovalores e crescimento assintótico

Procure soluções da forma $\mathbf{n}_t=\lambda^t\mathbf{v}$. A substituição em $\mathbf{n}_{t+1}=L\mathbf{n}_t$ dá $L\mathbf{v}=\lambda\mathbf{v}$, logo $\lambda$ é um autovalor. Para a matriz de dois estágios a equação característica é $\det(L-\lambda I)=(f_1-\lambda)(-\lambda)-f_2 s_1=0$, que se expande para $\lambda^2-f_1\lambda-f_2 s_1=0$. As raízes são $\lambda_{\pm}=\frac{f_1\pm\sqrt{f_1^2+4f_2 s_1}}{2}$. Com fecundidades e sobrevivência não negativas, o autovalor dominante $\lambda_+$ é real, não negativo e maior em módulo do que qualquer outro autovalor, por Perron-Frobenius. O crescimento de longo prazo é aproximadamente $\lambda_+^t$ vezes o autovetor dominante.

## Dedução

### Distribuição etária estável

O autovetor $\mathbf{v}$ correspondente a $\lambda_+$ fornece a distribuição etária estável. Para a matriz de dois estágios, a segunda linha de $L\mathbf{v}=\lambda\mathbf{v}$ dá $s_1 v_1=\lambda v_2$, logo $v_2/v_1=s_1/\lambda_+$. Normalizando $v_1+v_2=1$, obtém-se a fração no estágio 2 como $\frac{v_2}{v_1+v_2}=\frac{s_1}{\lambda_+ + s_1}$ e a fração no estágio 1 como $\frac{\lambda_+}{\lambda_+ + s_1}$. Com o passar do tempo, as proporções etárias convergem para esse vetor se a matriz for primitiva. Perron-Frobenius também garante que existe um autovetor não negativo para $\lambda_+$, o que torna a distribuição estável biologicamente significativa.

## Exemplo resolvido

Sejam $f_1=0$, $f_2=12$ e $s_1=0,5$, um organismo semélparo que se reproduz apenas no segundo ano. A equação característica é $\lambda^2-0\cdot\lambda-12\cdot 0,5=0$, logo $\lambda^2=6$ e $\lambda_+=\sqrt{6}\approx 2,449$. A fração estável no estágio 2 é $s_1/(\lambda_+ + s_1)=0,5/(2,449+0,5)\approx 0,1695$, que é 16,95 por cento. Se o vetor atual é $(40,60)^T$, o próximo vetor é $(12\cdot 60, 0,5\cdot 40)^T=(720,20)^T$ com total 740. Repetindo, a razão tende para $v_2/v_1=0,5/2,449\approx 0,204$.

## Contraexemplo e limitações

Uma matriz de Leslie pode ter autovalores negativos; por exemplo, quando $f_1=0$ e $f_2 s_1>0$ as duas raízes são $\pm\sqrt{f_2 s_1}$. A raiz negativa tem o mesmo módulo que a raiz positiva, então a população pode apresentar oscilações de período dois antes que o modo positivo domine, se o vetor inicial tiver uma componente ao longo do autovetor negativo. Para uma matriz primitiva com estrutura de laço positiva, o autovalor dominante é estritamente maior em módulo. Outra limitação é que a matriz supõe ambiente constante e ausência de dependência da densidade; acrescentar dependência da densidade transforma a projeção linear em uma aplicação não linear cuja dinâmica pode diferir radicalmente.

### Erro comum

Os estudantes frequentemente usam a soma da primeira linha como a taxa de crescimento populacional, mas essa soma é a fecundidade total se todas as classes fossem igualmente abundantes, e não o autovalor. Eles também esquecem de incluir a sobrevivência do estágio 1 na população total seguinte, calculando apenas os nascimentos. Por fim, podem chamar o autovetor de contagem populacional quando ele é apenas um vetor de proporcionalidade; sua escala é arbitrária e deve ser normalizada para comparar frações.

## Conceitos relacionados

Esta aula se apoia em matrizes, autovalores e crescimento exponencial. Ela leva à teoria de Perron-Frobenius para populações estruturadas por idade, ao tempo de geração e à equação de Euler-Lotka.
