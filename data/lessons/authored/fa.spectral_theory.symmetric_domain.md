# Operadores simétricos e condições de domínio

Um operador ilimitado é simétrico quando sua expressão de produto interno não tem termo de fronteira em seu domínio. Diferentemente dos operadores simétricos limitados, um operador simétrico ilimitado não precisa ser autoadjunto; a autoadjunção é controlada por seu domínio e pelos índices de deficiência.

## Operadores simétricos e termos de fronteira

Seja $H$ um espaço de Hilbert e seja $T$ um operador linear definido em um subespaço linear denso $\operatorname{dom}T\subseteq H$. Então $T$ é **simétrico** quando $\langle Tx,y\rangle=\langle x,Ty\rangle$ para todos $x,y\in\operatorname{dom}T$. Equivalentemente, $T\subseteq T^*$, ou seja, $\operatorname{dom}T\subseteq\operatorname{dom}T^*$ e $T^*x=Tx$ em $\operatorname{dom}T$. Para o operador derivada $T=d/dx$ em $L^2(0,1)$ com um domínio suave, a integração por partes fornece $\langle Tf,g\rangle-\langle f,Tg\rangle=f(1)\overline{g(1)}-f(0)\overline{g(0)}$. Com valores de fronteira reais $f(1)=a$, $g(1)=b$, $f(0)=c$ e $g(0)=d$, o termo de fronteira é $ab-cd$; para $a=2$, $b=3$, $c=-1$ e $d=4$, isso é $6-(-4)=10$. O operador é simétrico no subespaço das funções que se anulam em ambos os extremos, pois então o termo de fronteira se anula para todos $f,g$. Um operador simétrico limitado em um espaço de Hilbert é automaticamente autoadjunto pelo teorema de Hellinger-Toeplitz; a distinção importa para operadores ilimitados.

## Índices de deficiência e o quociente de domínios

Seja $T$ um operador simétrico fechado com domínio denso. Seus **índices de deficiência** são $m=\dim\ker(T^*-iI)$ e $n=\dim\ker(T^*+iI)$.

## Teorema

A decomposição de von Neumann de $\operatorname{dom}T^*$ fornece $\dim(\operatorname{dom}T^*/\operatorname{dom}T)=m+n$, e $T$ tem uma extensão autoadjunta se e somente se $m=n$. Em particular, $T$ é autoadjunto exatamente quando $m=n=0$. Com $m=5$ e $n=7$, o quociente $\operatorname{dom}T^*/\operatorname{dom}T$ tem dimensão 12, e não existe extensão autoadjunta porque os índices diferem. Os números $m$ e $n$ são estáveis sob a tomada de fechos: substituir $T$ por seu fecho não altera os índices de deficiência de um operador simétrico.

### Esboço da demonstração

**Esboço da demonstração:** resolva $(T^*\mp iI)x=0$; as dimensões desses espaços de soluções medem quantas condições de fronteira ainda estão livres em relação ao operador maximal $T^*$, e um domínio autoadjunto seleciona um subespaço lagrangiano de dimensão $m$ quando $m=n$.

## Extensões autoadjuntas e parâmetros unitários

Quando um operador simétrico fechado tem índices de deficiência iguais $m=n=p$, suas extensões autoadjuntas são parametrizadas por isomorfismos unitários entre os espaços de deficiência $\ker(T^*-iI)$ e $\ker(T^*+iI)$, de modo que o espaço de parâmetros é $U(p)$, de dimensão real $p^2$.

## Exemplo resolvido

Se o índice de deficiência total é escrito como uma soma de duas parcelas de fronteira $p=m+n$, o espaço de parâmetros das extensões tem dimensão real $(m+n)^2$; com $m=6$ e $n=2$, obtemos $p=8$ e dimensão 64. Para a derivada de primeira ordem minimal em um intervalo, os índices de deficiência são $(1,1)$ e as extensões autoadjuntas são os operadores momento com condições de fronteira periódicas ou quase periódicas, correspondendo a fases $U(1)$ no círculo unitário. Escolher o domínio é, portanto, tão importante quanto escolher a expressão diferencial: a mesma expressão $d/dx$ é simétrica em domínios diferentes, mas autoadjunta apenas em uma família específica.

## Contraexemplo

O operador $T=-i\,d/dx$ em $L^2(0,1)$ com domínio $\operatorname{dom}T=H^1_0(0,1)$ é simétrico porque as funções do domínio se anulam em ambos os extremos, de modo que o termo de fronteira da integração por partes é zero. Seu adjunto é $-i\,d/dx$ em $H^1(0,1)$ sem condições de fronteira, e os índices de deficiência são $(1,1)$: as funções que resolvem $T^*x=\pm i x$ são exponenciais que não se anulam em ambos os extremos. Assim, $T$ é simétrico, mas não autoadjunto, mostrando que simetria e autoadjunção diferem quando os operadores são ilimitados.

### Erro comum

Tratar simétrico e autoadjunto como sinônimos para operadores ilimitados, ou ignorar o domínio ao verificar o termo de fronteira da integração por partes. Em um espaço de Hilbert de dimensão finita, um operador simétrico limitado é autoadjunto, mas um operador ilimitado precisa de uma condição de domínio, como condições de fronteira periódicas ou de Dirichlet, que faça o termo de fronteira se anular para todos os pares no domínio.

## Conceitos relacionados

Esta aula se baseia em Operadores adjuntos, operadores ilimitados e integração por partes. Ela prepara o Teorema espectral para operadores autoadjuntos limitados, o teorema de Stone e a teoria das extensões autoadjuntas.
