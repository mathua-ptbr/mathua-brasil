# Criptografia de chave pública e RSA

Como duas pessoas que nunca se encontraram podem trocar segredos abertamente? A resposta remodelou o comércio: torne o método de *criptografia* público e mantenha privado apenas o seu *desfazer*.

O RSA é o esquema clássico. Alice escolhe dois primos grandes \(p\) e \(q\), publica o produto deles \(N = pq\) junto com um expoente \(e\) escolhido coprimo a \((p-1)(q-1)\), e calcula sua chave privada \(d\) com \(ed \equiv 1 \pmod{(p-1)(q-1)}\). Para enviar uma mensagem codificada como um número \(m < N\), Bob transmite

\[
c \equiv m^{e} \pmod{N},
\]

o que qualquer um pode fazer, pois \(N\) e \(e\) são públicos. Alice recupera \(m\) calculando \(c^{d} \bmod N\).

Por que a descriptografia funciona? O teorema de Euler (a generalização do pequeno teorema de Fermat para módulos compostos) garante \(m^{ed} \equiv m \pmod N\) sempre que \(\gcd(m,N)=1\), porque \(ed = 1 + k(p-1)(q-1) = 1 + k\varphi(N)\).

A segurança repousa em uma assimetria de esforço: multiplicar \(p\\cdot q\) é instantâneo, mas fatorar \(N\) de volta em seus primos é considerado intratável para \(N\) de mil bits. Um espião sabe tudo, exceto a fatoração, e sem ela, calcular \(d\) a partir de \((N,e)\) está fora de alcance com os métodos conhecidos. Cada handshake HTTPS que você usa toma emprestada essa ideia.
