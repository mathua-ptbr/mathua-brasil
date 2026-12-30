# Populações estruturadas e a matriz de próxima geração

Quando a infecção passa por múltiplos estágios ou tipos de hospedeiro, uma única razão escalar $\beta/\gamma$ deixa de fornecer o número de reprodução. A matriz de próxima geração combina transmissão e progressão entre os estados infectados. Seu raio espectral é o número básico de reprodução: se ele excede um, a infecção pode crescer, e se está abaixo de um, a infecção se extingue.

## Hipóteses do modelo

Sejam os estados infectados reunidos em um vetor $\mathbf{x}$ de $m$ compartimentos. As novas infecções produzidas por cada estado são descritas por uma matriz não negativa $F$, e as transições entre estados infectados, como recuperação ou progressão, são descritas por uma matriz $V$ com a convenção padrão de próxima geração, em que $V^{-1}$ captura o tempo esperado de permanência em cada estado. A matriz de próxima geração é $K=FV^{-1}$, com entradas $K_{ij}$ dando as novas infecções no estado $i$ produzidas por um indivíduo no estado $j$ ao longo de sua permanência. O número de reprodução é o raio espectral $\rho(K)$. Para modelos estruturados de gerações discretas, pode-se também definir diretamente uma matriz de projeção não negativa.

## Matriz de próxima geração

Para dois tipos infectados com matriz de transmissão $F$ e matriz de transição-remoção $V$, a matriz de próxima geração é $K=FV^{-1}$. Sua entrada $K_{ij}$ é o número esperado de infecções do tipo $i$ geradas por um indivíduo infectado do tipo $j$ durante todo o seu tempo de vida infeccioso. Para uma estrutura simples de dois estágios $K=\begin{pmatrix}k_{11}&k_{12}\\k_{21}&k_{22}\end{pmatrix}$, o raio espectral é o maior autovalor. No caso comum $k_{22}=0$, o polinômio característico é $\lambda^2-k_{11}\lambda-k_{12}k_{21}=0$, cujo autovalor dominante positivo é $\lambda_+=\frac{k_{11}+\sqrt{k_{11}^2+4k_{12}k_{21}}}{2}$. Se $K$ é primitiva e não negativa, o teorema de Perron-Frobenius garante um autovalor dominante positivo e um autovetor positivo.

## Raio espectral como número de reprodução

O número de reprodução é $R_0=\rho(K)$, o raio espectral da matriz de próxima geração. Se $R_0>1$, a infecção pode crescer em uma população estruturada totalmente suscetível, pois o autovetor dominante é amplificado a cada geração. Se $R_0<1$, o raio espectral menor que um faz $K^n\to 0$ e a infecção se extingue. Para $K=\begin{pmatrix}k_{11}&k_{12}\\k_{21}&0\end{pmatrix}$, o polinômio característico é $\lambda^2-k_{11}\lambda-k_{12}k_{21}=0$. O autovalor positivo é maior que $k_{11}$ sempre que $k_{12}k_{21}>0$, de modo que a transmissão entre tipos se soma à transmissão do mesmo tipo. Quando $k_{11}=0$ e $k_{22}=0$, a matriz é bipartida, seus autovalores são $\pm\sqrt{k_{12}k_{21}}$ e o raio espectral é $\sqrt{k_{12}k_{21}}$.

## Dedução

### Ciclos de transmissão de dois tipos

Para um sistema de dois tipos com $K=\begin{pmatrix}0&k_{12}\\k_{21}&0\end{pmatrix}$, a transmissão alterna entre os tipos. Partindo de um caso do tipo 2, obtêm-se $k_{12}$ infecções do tipo 1, cada uma das quais gera $k_{21}$ infecções do tipo 2, de modo que, em dois passos, o fator de multiplicação é $k_{12}k_{21}$ e o fator por geração é $\sqrt{k_{12}k_{21}}$. Essa estrutura ocorre em ciclos de transmissão por vetores ou hospedeiro-vetor e em doenças com estágios alternados obrigatórios. O raio espectral $\sqrt{k_{12}k_{21}}$ é igual a um quando o produto das duas rotas de transmissão é igual a um. Aplicar o operador de próxima geração a um vetor inicial de infectados $\mathbf{x}_0$ fornece as contagens esperadas por estágio $K\mathbf{x}_0$; por exemplo, a primeira componente de $K\mathbf{x}_0$ para $K=\begin{pmatrix}k_{11}&k_{12}\\k_{21}&k_{22}\end{pmatrix}$ é $k_{11}x_1+k_{12}x_2$.

## Exemplo resolvido

Tome $K=\begin{pmatrix}2&3\\4&0\end{pmatrix}$. Então $k_{11}=2$, $k_{12}=3$, $k_{21}=4$ e a equação característica é $\lambda^2-2\lambda-12=0$. O autovalor dominante positivo é $\lambda_+=\frac{2+\sqrt{4+48}}{2}=\frac{2+\sqrt{52}}{2}\approx \frac{2+7,211}{2}\approx 4,606$. Como $R_0\approx 4,606>1$, a infecção cresce. Se as contagens iniciais são $I_1=10$ e $I_2=5$, a contagem do estágio 1 na próxima geração é $k_{11}I_1+k_{12}I_2=2\cdot 10+3\cdot 5=35$. Para uma matriz puramente alternada com $k_{12}=9$ e $k_{21}=4$, o raio espectral é $\sqrt{36}=6$.

## Contraexemplo e limitações

A matriz de próxima geração deve ser construída a partir da decomposição correta entre novas infecções e transições; colocar a recuperação em $F$ em vez de $V$ pode inflar artificialmente $R_0$. O raio espectral pode ser complexo em uma matriz que não é irredutível, e apenas matrizes não negativas são biologicamente válidas para $K$. Para uma matriz redutível com múltiplos blocos, pode haver vários autovalores positivos de igual magnitude, e a afirmação simples de que $R_0$ está associado a um único autovetor positivo requer primitividade. Por fim, uma matriz de próxima geração calculada a partir de um modelo não linear no equilíbrio livre de doença não prediz por si só a prevalência endêmica longe desse equilíbrio.

### Erro comum

Os estudantes frequentemente somam as entradas de $K$ ou tomam o traço em vez do raio espectral; para $\begin{pmatrix}0&9\\4&0\end{pmatrix}$, o traço é zero, embora $R_0=6$. Eles também calculam o determinante ou usam a maior soma de linha sem verificar se isso é igual a um autovalor. Por fim, podem esquecer que a transmissão entre dois tipos exige multiplicar os dois pesos de rota sob uma raiz quadrada quando a transmissão do mesmo tipo está ausente.

## Conceitos relacionados

Esta aula se baseia na latência do SEIR, em R0 e na teoria de Perron-Frobenius. Ela conduz aos números de reprodução de doenças transmitidas por vetores e a modelos epidêmicos de múltiplos estágios.
