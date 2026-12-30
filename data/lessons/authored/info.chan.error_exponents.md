# Expoentes de erro de codificação aleatória e função de confiabilidade

A capacidade diz se a probabilidade de erro pode tender a zero a uma dada taxa, enquanto os expoentes de erro dizem com que rapidez ela tende a zero com o comprimento do bloco. A codificação aleatória fornece cotas exponenciais explícitas por meio do parâmetro de Bhattacharyya, da taxa de corte e do expoente de erro de Gallager.

## Expoente de erro de codificação aleatória

Para um canal discreto sem memória com lei de entrada $p_X$, a função de Gallager é
$$E_0(\rho,p_X)=-\log_2\sum_{y\in\mathcal Y}\left(\sum_{x\in\mathcal X}p_X(x)W(y\mid x)^{1/(1+\rho)}\right)^{1+\rho}$$
para $0\le\rho\le 1$. O expoente de codificação aleatória é $E_r(R)=\max_{0\le\rho\le1}[E_0(\rho,p_X)-\rho R]$ maximizado sobre as leis de entrada. Um livro-código aleatório de $2^{nR}$ palavras-código tem probabilidade média de erro no máximo $2^{-nE_r(R)}$ quando o expoente é positivo, de modo que $E_r(R)>0$ para todo $R<C$. A função de confiabilidade $E(R)$ é o maior expoente de erro alcançável para a taxa $R$ e satisfaz $E(R)\ge E_r(R)$.

## Parâmetro de Bhattacharyya e taxa de corte

Para um canal binário simétrico com probabilidade de cruzamento $e$, o parâmetro de Bhattacharyya é
$$Z=2\sqrt{e(1-e)}.$$
A cota de Bhattacharyya aos pares fornece $P_e\le (M-1)Z^n$ para $M$ palavras-código sob decodificação por máxima verossimilhança. A taxa de corte é
$$R_0=1-\log_2(1+Z)=1-\log_2\bigl(1+2\sqrt{e(1-e)}\bigr).$$
Em $\rho=1$ a função de Gallager é igual a $R_0$ e o expoente de codificação aleatória satisfaz $E_r(R)\ge R_0-R$ para $R\le R_0$. A taxa de corte é uma cota inferior para a capacidade e é igual a $1-h_2(e)$ apenas no limite sem ruído $e\to0$.

## Cota de união e função de confiabilidade

A cota de união sobre os erros aos pares fornece o logaritmo negativo na base dois do prefator de erro $M Z^n$ como
$$-\log_2(M Z^n)=-\log_2 M-n\log_2 Z=n\left(-\log_2 Z-R\right).$$
Esse expoente é positivo quando $R<-\log_2 Z$. O limiar de corte mais refinado $R_0=1-\log_2(1+Z)$ está abaixo de $-\log_2 Z$ e marca onde a cota de corte elementar perde a positividade. A comunicação confiável à taxa $R<C$ tem expoente de erro positivo mesmo quando a simples cota de união aos pares não é justa, e a função de confiabilidade $E(R)$ é positiva em todo o intervalo $[0,C)$.

## Dedução

Para um canal binário simétrico com probabilidade de cruzamento $e$, o coeficiente de Bhattacharyya entre duas palavras-código é $Z=\sum_y\sqrt{W(y\mid 0)W(y\mid 1)}=2\sqrt{e(1-e)}$. Para $M$ palavras-código equiprováveis e decodificação por máxima verossimilhança, a cota de união aos pares fornece $P_e\le (M-1)Z^n$. Escrevendo $M=2^{nR}$ obtém-se o expoente $-\log_2((M-1)Z^n)\approx n(-\log_2 Z-R)$, positivo quando $R<-\log_2 Z$. Em $\rho=1$, o $E_0$ de Gallager fornece a taxa de corte mais precisa $R_0=1-\log_2(1+Z)$.

## Exemplo resolvido

Considere um BSC com probabilidade de cruzamento $e=1/8$. Então $h_2(1/8)=0,543564$ bits e a capacidade é $C=1-0,543564=0,456436$ bits por uso. O parâmetro de Bhattacharyya é
$$Z=2\sqrt{(1/8)(7/8)}=\tfrac{\sqrt7}{4}=0,661438.$$
A taxa de corte é $R_0=1-\log_2(1+0,661438)=1-0,732432=0,267568$ bits por uso, que é estritamente menor que a capacidade. Para $M=2$ e $n=10$, o expoente da cota de união é
$$-\log_2(2 Z^{10})=-1-10\log_2(0,661438)=-1+10(0,596323)=4,963225\text{ bits},$$
de modo que a cota de Bhattacharyya prevê probabilidade de erro no máximo $2^{-4,963225}\approx 0,0321$.

## Contraexemplo

As cotas de união de Bhattacharyya tornam-se inúteis quando seu expoente é negativo. Para o mesmo BSC com $e=1/8$ e um código de taxa $R=0,4$ bits por uso com comprimento de bloco $n=20$, o código tem $M=2^8=256$ palavras-código. A cota fornece $M-1$ vezes $Z^{20}$, cujo expoente na base dois é $-8-20\log_2 Z=-8+11,926=3,926$ e ainda é positivo aqui, mas em $n=10$ com $M=256$ o expoente é $-8+5,963=-2,037$, de modo que a cota excede um e não fornece garantia útil, embora $R=0,4<C$ seja alcançável com uma análise de expoente melhor.

### Erro comum

Um erro comum é identificar o parâmetro de Bhattacharyya $Z$ com a capacidade ou com uma probabilidade de erro; ele é um parâmetro de sobreposição aos pares entre duas distribuições de saída. Outro erro é afirmar que a taxa de corte é igual à capacidade ou que o expoente elementar da cota de união é o expoente de confiabilidade ótimo. Capacidade, taxa de corte e a verdadeira função de confiabilidade são quantidades distintas.

## Conceitos relacionados

Esta aula baseia-se na alcançabilidade da codificação e nos conjuntos conjuntamente típicos e conecta-se à capacidade de canal e à análise de probabilidade de erro.
